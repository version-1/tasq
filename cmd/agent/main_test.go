package main

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/version-1/tasq/db/migrations"
	"github.com/version-1/tasq/internal/agent/store"
	"github.com/version-1/tasq/internal/config"
	"github.com/version-1/tasq/internal/migration"
)

func TestModelFlags(t *testing.T) {
	for _, tt := range []struct {
		args          []string
		model, effort string
	}{
		{nil, "", ""},
		{[]string{"-model", "test-model"}, "test-model", ""},
		{[]string{"-reasoning-effort", "low"}, "", "low"},
		{[]string{"-model", "test-model", "-reasoning-effort", "high"}, "test-model", "high"},
	} {
		var cfg config.Agent
		flags := flag.NewFlagSet("agent", flag.ContinueOnError)
		modelFlags(flags, &cfg)
		check(t, flags.Parse(tt.args))
		if cfg.Model != tt.model || cfg.ReasoningEffort != tt.effort {
			t.Errorf("%v: got model %q, effort %q", tt.args, cfg.Model, cfg.ReasoningEffort)
		}
	}
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestAppServer(t *testing.T) {
	if os.Getenv("FAKE_CODEX") != "1" {
		return
	}
	check(t, os.WriteFile("pid", []byte(strconv.Itoa(os.Getpid())), 0600))
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		var r struct {
			ID     int
			Method string
			Params struct{ Model, Effort string }
		}
		check(t, json.Unmarshal(scanner.Bytes(), &r))
		switch r.Method {
		case "initialize":
			fmt.Printf(`{"id":%d,"result":{}}`+"\n", r.ID)
		case "initialized":
		case "thread/start":
			fmt.Printf(`{"id":%d,"result":{"isolatedDynamicTools":true,"approvalPolicy":"never","sandbox":{"type":"readOnly","networkAccess":false},"thread":{"id":"th","ephemeral":true,"cliVersion":"0.179.0","environments":[]}}}`+"\n", r.ID)
		case "turn/start":
			if r.Params.Model != "test-model" || r.Params.Effort != "high" {
				os.Exit(2)
			}
			fmt.Printf(`{"id":%d,"result":{"turn":{"id":"turn"}}}`+"\n", r.ID)
			fmt.Println(`{"method":"item/completed","params":{"threadId":"th","turnId":"turn","item":{"type":"agentMessage","phase":"final_answer","text":"done"}}}`)
			fmt.Println(`{"method":"turn/completed","params":{"threadId":"th","turn":{"id":"turn","status":"completed"}}}`)
		default:
			os.Exit(3)
		}
	}
}

func listen(t *testing.T) net.Listener {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	check(t, err)
	t.Cleanup(func() { l.Close() })
	return l
}

func seed(t *testing.T, home string) {
	ctx := t.Context()
	path := config.AgentDBPath(home)
	raw, err := sql.Open("sqlite", path)
	check(t, err)
	_, err = migration.NewManager(raw, migrations.Files, "agent").Apply(ctx)
	check(t, err)
	check(t, raw.Close())
	db, err := store.Open(ctx, path)
	check(t, err)
	defer db.Close()
	const stamp = "2020-01-01T00:00:00Z"
	task, err := db.CreateTask(ctx, store.Task{ProjectID: 1, Name: "old", Instruction: "old", Enabled: true, StartedAt: stamp, ScheduledAt: new(stamp)})
	check(t, err)
	_, err = db.Queue(ctx, 1, task.ID, stamp)
	check(t, err)
	_, err = db.ClaimNext(ctx, 1, stamp)
	check(t, err)
}

func request(t *testing.T, method, url, body string, status int) string {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, url, strings.NewReader(body))
	check(t, err)
	client := http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	check(t, err)
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	check(t, err)
	if resp.StatusCode != status {
		t.Fatalf("%s: %d %s", url, resp.StatusCode, data)
	}
	return string(data)
}

func TestService(t *testing.T) {
	t.Setenv("TQ_HOME", t.TempDir())
	home, err := config.EnsureHome()
	check(t, err)
	seed(t, home)
	bin := t.TempDir()
	exe, err := os.Executable()
	check(t, err)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	check(t, os.WriteFile(filepath.Join(bin, "codex"), []byte("#!/bin/sh\nexport FAKE_CODEX=1\nexec \""+exe+"\" -test.run=^TestAppServer$\n"), 0700))
	l := listen(t)
	cfg := config.Agent{Addr: l.Addr().String(), TrackerURL: "http://127.0.0.1:1234", BinDir: bin, Limit: 1, Timeout: 5 * time.Second, Model: "test-model", ReasoningEffort: "high"}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	if err := run(ctx, cfg); !errors.Is(err, syscall.EADDRINUSE) {
		t.Fatalf("occupied: %v", err)
	}
	check(t, l.Close())
	done := make(chan error, 1)
	go func() { done <- run(ctx, cfg); close(done) }()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			check(t, err)
		case <-time.After(5 * time.Second):
			t.Error("service did not stop")
		}
	})
	deadline := time.Now().Add(5 * time.Second)
	for {
		// The listener is reserved before recovery and state publication.
		state, err := config.ReadState()
		check(t, err)
		if state.Agent != nil {
			break
		}
		select {
		case err := <-done:
			t.Fatalf("early exit: %v", err)
		case <-time.After(10 * time.Millisecond):
		}
		if time.Now().After(deadline) {
			t.Fatal("startup timeout")
		}
	}
	state, err := config.ReadState()
	check(t, err)
	if state.Agent == nil || state.Agent.Addr != cfg.Addr || state.Agent.PID != os.Getpid() || state.Agent.DB != config.AgentDBPath(home) {
		t.Fatalf("agent state: %+v", state.Agent)
	}
	origin, ok, err := config.AgentURLFromState()
	check(t, err)
	if !ok || origin != "http://"+cfg.Addr {
		t.Fatalf("agent origin: %q", origin)
	}
	base := origin + "/api/v1/projects/1/tasks"
	const task = `{"name":"test","instruction":"hello","repeat":false}`
	request(t, "POST", base, task, 500)
	name, err := config.TasqCommand()
	check(t, err)
	check(t, os.WriteFile(filepath.Join(bin, name), []byte(`#!/bin/sh
[ "$*" = "--api-url=http://127.0.0.1:1234 --output=json project list" ] || exit 1
echo '[{"id":1,"key":"demo"}]'
`), 0700))
	request(t, "GET", strings.Replace(base, "/1/", "/2/", 1), "", 404)
	history := request(t, "GET", base+"/1/runs", "", 200)
	if !strings.Contains(history, `"status":"interrupted"`) || !strings.Contains(history, `"status":"skipped"`) {
		t.Fatal(history)
	}
	other := cfg
	spare := listen(t)
	other.Addr = spare.Addr().String()
	check(t, spare.Close())
	if err := run(ctx, other); !errors.Is(err, syscall.EWOULDBLOCK) {
		t.Fatalf("duplicate: %v", err)
	}
	created := request(t, "POST", base, task, 201)
	if !strings.Contains(created, `"id":2,`) {
		t.Fatal(created)
	}
	deadline = time.Now().Add(6 * time.Second)
	for {
		history = request(t, "GET", base+"/2/runs", "", 200)
		if strings.Contains(history, `"status":"succeeded"`) && strings.Contains(history, `"final_answer":"done"`) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal(history)
		}
		time.Sleep(50 * time.Millisecond)
	}
	data, err := os.ReadFile(filepath.Join(config.SystemDir(home), "agent-codex", "pid"))
	check(t, err)
	pid, err := strconv.Atoi(string(data))
	check(t, err)
	check(t, syscall.Kill(pid, 0))
	cancel()
	select {
	case err := <-done:
		check(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("shutdown timeout")
	}
	state, err = config.ReadState()
	check(t, err)
	if state.Agent != nil {
		t.Fatal("agent state still present after shutdown")
	}
	if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("child still alive: %v", err)
	}
}
