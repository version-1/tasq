package codex

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func setup(t *testing.T) (*Client, context.Context, func() string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "requests")
	t.Setenv("TASQ_TEST_CODEX", path)
	t.Setenv("GORACE", "atexit_sleep_ms=0")
	c := New(3*time.Second, os.Args[0], "-test.run=^TestServer$")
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
	r := RunRequest{AgentID: 1, Instruction: "first\nline", Bind: func(id string) error { saved = id; return nil }}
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
	check("thread1/next")
	old := saved
	r.ThreadID = ""
	check("thread2/next")
	if err := c.Archive(ctx, 1, old); err != nil {
		t.Fatal(err)
	}
	r.ThreadID = saved
	check("thread2/next")
	requests := log()
	if strings.Count(requests, "initialize ") != 1 || strings.Count(requests, "thread/start") != 2 || strings.Contains(requests, "thread/resume") || !strings.Contains(requests, "thread/archive thread1") {
		t.Fatal(requests)
	}
}

func TestInterleaved(t *testing.T) {
	c, ctx, log := setup(t)
	var group sync.WaitGroup
	for i, text := range []string{"left", "right"} {
		group.Go(func() {
			id := "session-" + text
			var methods []string
			got, err := c.Run(ctx, RunRequest{AgentID: int64(i + 1), ThreadID: id, Instruction: text, Notify: func(e Event) {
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

func start(t *testing.T, c *Client, ctx context.Context, id int64, thread, text string) <-chan outcome {
	t.Helper()
	started := make(chan struct{}, 1)
	done := make(chan outcome, 1)
	go func() {
		answer, err := c.Run(ctx, RunRequest{AgentID: id, ThreadID: thread, Instruction: text, Notify: func(e Event) {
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
	a := start(t, c, target, 1, "a", "hold")
	b := start(t, c, ctx, 2, "b", "peer")
	if err := c.Archive(ctx, 1, "a"); !errors.Is(err, ErrBusy) {
		t.Fatal(err)
	}
	cancel()
	if got := <-a; !errors.Is(got.err, context.Canceled) {
		t.Fatal(got)
	}
	if got := <-b; got.err != nil || got.answer != "b/peer" {
		t.Fatal(got)
	}
	got, err := c.Run(ctx, RunRequest{AgentID: 1, ThreadID: "a", Instruction: "again"})
	if err != nil || got != "a/again" {
		t.Fatal(got, err)
	}
	requests := log()
	if !strings.Contains(requests, "turn/interrupt a turn1") || strings.Count(requests, "thread/resume a") != 1 {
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
		_, err := c.Run(target, RunRequest{AgentID: 1, ThreadID: "a", Instruction: "delay"})
		done <- err
	}()
	for !strings.Contains(log(), "turn/start a") {
		if ctx.Err() != nil {
			t.Fatal(ctx.Err())
		}
		time.Sleep(time.Millisecond)
	}
	cancel()
	answer, err := c.Run(ctx, RunRequest{AgentID: 2, ThreadID: "b", Instruction: "release"})
	if err != nil || answer != "b/release" {
		t.Fatal(answer, err)
	}
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if !strings.Contains(log(), "turn/interrupt a turn1") {
		t.Fatal(log())
	}
}

func TestCrash(t *testing.T) {
	c, ctx, log := setup(t)
	a := start(t, c, ctx, 1, "a", "hold")
	_, err := c.Run(ctx, RunRequest{AgentID: 2, ThreadID: "b", Instruction: "crash"})
	if !errors.Is(err, ErrDisconnected) {
		t.Fatal(err)
	}
	if got := <-a; !errors.Is(got.err, ErrDisconnected) {
		t.Fatal(got)
	}
	got, err := c.Run(ctx, RunRequest{AgentID: 1, ThreadID: "a", Instruction: "again"})
	if err != nil || got != "a/again" {
		t.Fatal(got, err)
	}
	requests := log()
	if strings.Count(requests, "initialize ") != 2 || strings.Count(requests, "thread/resume a") != 2 || strings.Count(requests, "turn/start") != 3 {
		t.Fatal(requests)
	}
}

func TestClose(t *testing.T) {
	c, ctx, _ := setup(t)
	a := start(t, c, ctx, 1, "a", "hold")
	c.Close()
	if got := <-a; !errors.Is(got.err, ErrDisconnected) {
		t.Fatal(got)
	}
	if _, err := c.Run(ctx, RunRequest{AgentID: 1}); !errors.Is(err, ErrClosed) {
		t.Fatal(err)
	}
}

func TestFailures(t *testing.T) {
	c, ctx, log := setup(t)
	failure := errors.New("save failed")
	_, err := c.Run(ctx, RunRequest{AgentID: 1, Bind: func(string) error { return failure }})
	if !errors.Is(err, failure) || strings.Contains(log(), "turn/start") {
		t.Fatal(err, log())
	}
	_, err = c.Run(ctx, RunRequest{AgentID: 1, Instruction: "failed"})
	if err == nil || err.Error() != "failed turn" {
		t.Fatal(err)
	}
}
