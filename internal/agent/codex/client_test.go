package codex

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/version-1/tasq/internal/agent/tools"
)

func executor(id int64) *tools.Executor {
	e, err := tools.New(id, "/unused", "http://localhost", true)
	if err != nil {
		panic(err)
	}
	return e
}

func setup(t *testing.T) (*Client, context.Context, func() string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "requests")
	t.Setenv("TASQ_TEST_CODEX", path)
	t.Setenv("GORACE", "atexit_sleep_ms=0")
	c := New(3*time.Second, "")
	c.command = func() *exec.Cmd { return exec.Command(os.Args[0], "-test.run=^TestServer$") }
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(func() { cancel(); c.Close() })
	return c, ctx, func() string {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
}

func TestSession(t *testing.T) {
	c, ctx, log := setup(t)
	var saved string
	r := RunRequest{Tools: executor(1), AgentID: 1, Instruction: "first\nline", Bind: func(id string) error { saved = id; return nil }}
	check := func(want string) {
		t.Helper()
		got, err := c.Run(ctx, r)
		if err != nil || got != want {
			t.Fatalf("Run = %q, %v, want %q", got, err, want)
		}
	}
	check("thread1/first\nline")
	if saved != "thread1" {
		t.Fatal(saved)
	}
	r.ThreadID = saved
	r.Instruction = "next"
	r.Model, r.ReasoningEffort = "test-model", "high"
	check("thread1/next")
	old := saved
	r.ThreadID = ""
	check("thread2/next")
	if err := c.Dispose(ctx, old); err != nil {
		t.Fatal(err)
	}
	r.ThreadID = saved
	check("thread2/next")
	requests := log()
	if strings.Count(requests, "settings test-model high") != 3 {
		t.Fatal(requests)
	}
	if strings.Count(requests, "initialize ") != 1 || strings.Count(requests, "thread/start") != 2 || strings.Contains(requests, "thread/resume") || !strings.Contains(requests, "thread/unsubscribe thread1") {
		t.Fatal(requests)
	}
}

func TestInterleaved(t *testing.T) {
	c, ctx, log := setup(t)
	var group sync.WaitGroup
	for i, text := range []string{"left", "right"} {
		group.Go(func() {
			var id string
			var methods []string
			got, err := c.Run(ctx, RunRequest{Tools: executor(1), AgentID: int64(i + 1), Bind: func(v string) error { id = v; return nil }, Instruction: text, Notify: func(e Event) {
				var params struct{ ThreadID string }
				if json.Unmarshal(e.Params, &params) != nil || params.ThreadID != id {
					t.Errorf("wrong event %s", e.Params)
				}
				methods = append(methods, e.Method)
			}})
			if err != nil || got != id+"/"+text || strings.Join(methods, ",") != "item/completed,turn/completed" {
				t.Errorf("got %q %v %v", got, err, methods)
			}
		})
	}
	group.Wait()
	if requests := log(); strings.Count(requests, "initialize ") != 1 {
		t.Fatal(requests)
	}
}

type outcome struct {
	answer string
	err    error
}

func start(t *testing.T, c *Client, ctx context.Context, id int64, text string) <-chan outcome {
	t.Helper()
	started := make(chan struct{}, 1)
	done := make(chan outcome, 1)
	go func() {
		answer, err := c.Run(ctx, RunRequest{Tools: executor(1), AgentID: id, Instruction: text, Notify: func(e Event) {
			if e.Method == "turn/started" {
				started <- struct{}{}
			}
		}})
		done <- outcome{answer, err}
	}()
	select {
	case <-started:
	case result := <-done:
		t.Fatalf("unexpected completion: %v", result)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	return done
}

func TestInterrupt(t *testing.T) {
	c, ctx, log := setup(t)
	target, cancel := context.WithCancel(ctx)
	defer cancel()
	a := start(t, c, target, 1, "hold")
	b := start(t, c, ctx, 2, "peer")
	if err := c.Archive(ctx, 1, "thread1"); !errors.Is(err, ErrBusy) {
		t.Fatal(err)
	}
	cancel()
	if got := <-a; !errors.Is(got.err, context.Canceled) {
		t.Fatal(got)
	}
	if got := <-b; got.err != nil || got.answer != "thread2/peer" {
		t.Fatal(got)
	}
	got, err := c.Run(ctx, RunRequest{Tools: executor(1), AgentID: 1, ThreadID: "thread1", Instruction: "again"})
	if err != nil || got != "thread1/again" {
		t.Fatal(got, err)
	}
	requests := log()
	if !strings.Contains(requests, "turn/interrupt thread1 turn1") || strings.Contains(requests, "thread/resume") {
		t.Fatal(requests)
	}
}

func TestCancelBeforeTurnResponse(t *testing.T) {
	c, ctx, log := setup(t)
	if _, err := c.connect(ctx); err != nil {
		t.Fatal(err)
	}
	target, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := c.Run(target, RunRequest{Tools: executor(1), AgentID: 1, Instruction: "delay"})
		done <- err
	}()
	for !strings.Contains(log(), "turn/start thread1") {
		if ctx.Err() != nil {
			t.Fatal(ctx.Err())
		}
		time.Sleep(time.Millisecond)
	}
	cancel()
	answer, err := c.Run(ctx, RunRequest{Tools: executor(1), AgentID: 2, Instruction: "release"})
	if err != nil || answer != "thread2/release" {
		t.Fatal(answer, err)
	}
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if !strings.Contains(log(), "turn/interrupt thread1 turn1") {
		t.Fatal(log())
	}
}

func TestCrash(t *testing.T) {
	c, ctx, log := setup(t)
	a := start(t, c, ctx, 1, "hold")
	_, err := c.Run(ctx, RunRequest{Tools: executor(1), AgentID: 2, Instruction: "crash"})
	if !errors.Is(err, ErrDisconnected) {
		t.Fatal(err)
	}
	if got := <-a; !errors.Is(got.err, ErrDisconnected) {
		t.Fatal(got)
	}
	var saved string
	r := RunRequest{Tools: executor(1), AgentID: 2, ThreadID: "thread2", Instruction: "again",
		Bind: func(id string) error { saved = id; return nil }}
	got, err := c.Run(ctx, r)
	if err != nil || saved != "thread1" || got != "thread1/again" {
		t.Fatal(saved, got, err)
	}
	r.ThreadID = saved
	if _, err := c.Run(ctx, r); err != nil {
		t.Fatal(err)
	}
	if requests := log(); strings.Count(requests, "initialize ") != 2 || strings.Contains(requests, "thread/resume") || strings.Count(requests, "thread/start") != 3 || strings.Count(requests, "turn/start") != 4 {
		t.Fatal(requests)
	}
}

func TestClose(t *testing.T) {
	c, ctx, _ := setup(t)
	a := start(t, c, ctx, 1, "hold")
	c.Close()
	if got := <-a; !errors.Is(got.err, ErrDisconnected) {
		t.Fatal(got)
	}
	if _, err := c.Run(ctx, RunRequest{Tools: executor(1), AgentID: 1}); !errors.Is(err, ErrClosed) {
		t.Fatal(err)
	}
}

func TestFailures(t *testing.T) {
	c, ctx, log := setup(t)
	failure := errors.New("save failed")
	_, err := c.Run(ctx, RunRequest{Tools: executor(1), AgentID: 1, Bind: func(string) error { return failure }})
	if !errors.Is(err, failure) || strings.Contains(log(), "turn/start") {
		t.Fatal(err, log())
	}
	_, err = c.Run(ctx, RunRequest{Tools: executor(1), AgentID: 1, Instruction: "failed"})
	if err == nil || err.Error() != "Codex authentication failed (401)" {
		t.Fatal(err)
	}
}

func TestProjectIsolation(t *testing.T) {
	c, ctx, log := setup(t)
	var group sync.WaitGroup
	var ids [2]string
	for i := range ids {
		group.Go(func() {
			id := int64(i + 1)
			answer, err := c.Run(ctx, RunRequest{AgentID: id, Tools: executor(id), Instruction: "probe", Bind: func(thread string) error { ids[i] = thread; return nil }})
			if err != nil || answer != ids[i]+"/probe" {
				t.Errorf("probe %q %v", answer, err)
			}
		})
	}
	group.Wait()
	for _, r := range []RunRequest{
		{AgentID: 1, Tools: executor(2), ThreadID: ids[0]},
		{AgentID: 2, Tools: executor(1), ThreadID: ids[0]},
		{AgentID: 1, Tools: executor(1), ThreadID: ids[1]},
	} {
		r.Bind = func(string) error { t.Fatal("replaced a live thread"); return nil }
		if _, err := c.Run(ctx, r); !errors.Is(err, ErrThread) {
			t.Fatal(err)
		}
	}
	if strings.Count(log(), "turn/start") != 2 {
		t.Fatal(log())
	}
}

func TestFailClosed(t *testing.T) {
	for unsafe, reason := range map[string]string{
		"missing": "isolatedDynamicTools", "version": "cliVersion requires >= 0.179.0, detected 0.99.0",
		"absent": "detected <missing>", "invalid": "detected <invalid>",
		"environment": "thread.environments", "absent-env": "thread.environments",
		"network": "sandbox.networkAccess", "absent-network": "sandbox.networkAccess",
		"approval": "approvalPolicy", "writable": "sandbox.type", "persistent": "thread.ephemeral",
	} {
		t.Run(unsafe, func(t *testing.T) {
			t.Setenv("TASQ_TEST_UNSAFE", unsafe)
			c, ctx, log := setup(t)
			if _, err := c.Run(ctx, RunRequest{AgentID: 1}); !errors.Is(err, tools.ErrDenied) {
				t.Fatal(err)
			}
			_, err := c.Run(ctx, RunRequest{AgentID: 1, Tools: executor(1), Bind: func(string) error { t.Fatal("bound unsafe thread"); return nil }})
			if !errors.Is(err, ErrIsolation) || !strings.Contains(err.Error(), reason) || strings.Contains(err.Error(), "secret-token") || strings.Contains(log(), "turn/start") {
				t.Fatal(err, log())
			}
		})
	}
}

func TestCommandEnvironment(t *testing.T) {
	home, workDir, custom := t.TempDir(), t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("UNRELATED_SECRET", "private")
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ setting, want string }{
		{"", filepath.Join(home, ".codex")}, {custom, custom}, {"relative", filepath.Join(cwd, "relative")},
	} {
		t.Setenv("CODEX_HOME", tc.setting)
		if tc.setting == "" {
			if err := os.Unsetenv("CODEX_HOME"); err != nil {
				t.Fatal(err)
			}
		}
		cmd := New(time.Second, workDir).command()
		if cmd.Dir != workDir || len(cmd.Env) != 2 || cmd.Env[0] != "CODEX_HOME="+tc.want || cmd.Env[1] != "HOME="+home {
			t.Error("unexpected Codex working directory or environment")
		}
	}
}

func TestCommandWithoutHome(t *testing.T) {
	t.Setenv("HOME", "")
	custom := t.TempDir()
	t.Setenv("CODEX_HOME", custom)
	c := New(time.Second, t.TempDir())
	if cmd := c.command(); cmd == nil || len(cmd.Env) != 1 || cmd.Env[0] != "CODEX_HOME="+custom {
		t.Fatal("explicit CODEX_HOME should work without HOME")
	}
	t.Setenv("CODEX_HOME", "")
	if c.command() != nil {
		t.Fatal("missing both homes must fail closed")
	}
}
