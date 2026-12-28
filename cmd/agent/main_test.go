package main

import (
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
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
	mode := os.Getenv("FAKE_CODEX")
	if mode != "success" && mode != "auth" && mode != "model" {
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
			if mode != "success" {
				data, err := os.ReadFile(filepath.Join(os.Getenv("CODEX_HOME"), "auth.json"))
				check(t, err)
				var auth struct{ Token string }
				check(t, json.Unmarshal(data, &auth))
				if auth.Token != dummyToken {
					os.Exit(4)
				}
				fmt.Fprintln(os.Stderr, "Bearer", auth.Token)
				if mode == "model" {
					fmt.Printf(`{"id":%d,"error":{"code":-32602,"message":"model is not supported for this account: Bearer %s"}}`+"\n", r.ID, auth.Token)
				} else {
					fmt.Printf(`{"id":%d,"result":{"turn":{"id":"turn"}}}`+"\n", r.ID)
					fmt.Printf(`{"method":"turn/completed","params":{"threadId":"th","turn":{"id":"turn","status":"failed","error":{"message":"401 Unauthorized: Bearer %s"}}}}`+"\n", auth.Token)
				}
				continue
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

const dummyToken = "agent-test-secret-178"

func serviceConfig(t *testing.T, mode string) (string, config.Agent, net.Listener) {
	t.Helper()
	userHome := t.TempDir()
	t.Setenv("HOME", userHome)
	codexHome := filepath.Join(userHome, ".codex")
	t.Setenv("CODEX_HOME", codexHome)
	check(t, os.Mkdir(codexHome, 0700))
	check(t, os.WriteFile(filepath.Join(codexHome, "auth.json"), []byte(`{"token":"`+dummyToken+`"}`), 0600))

	t.Setenv("TQ_HOME", t.TempDir())
	home, err := config.EnsureHome()
	check(t, err)
	seed(t, home)
	bin := t.TempDir()
	exe, err := os.Executable()
	check(t, err)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	check(t, os.WriteFile(filepath.Join(bin, "codex"), []byte("#!/bin/sh\nexport FAKE_CODEX="+mode+"\nexec \""+exe+"\" -test.run=^TestAppServer$\n"), 0700))
	l := listen(t)
	cfg := config.Agent{Addr: l.Addr().String(), TrackerURL: "http://127.0.0.1:1234", BinDir: bin, Limit: 1, Timeout: 5 * time.Second, Model: "test-model", ReasoningEffort: "high"}
	return home, cfg, l
}

func startService(t *testing.T, cfg config.Agent) func() {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- run(ctx, cfg); close(done) }()
	stop := func() {
		cancel()
		select {
		case err := <-done:
			check(t, err)
		case <-time.After(5 * time.Second):
			t.Fatal("service did not stop")
		}
	}
	t.Cleanup(stop)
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
	return stop
}

func installTrackerStub(t *testing.T, bin string) {
	t.Helper()
	name, err := config.TasqCommand()
	check(t, err)
	check(t, os.WriteFile(filepath.Join(bin, name), []byte(`#!/bin/sh
[ "$*" = "--api-url=http://127.0.0.1:1234 --output=json project list" ] || exit 1
echo '[{"id":1,"key":"demo","name":"Demo","description":"private"}]'
`), 0700))
}

func TestService(t *testing.T) {
	home, cfg, l := serviceConfig(t, "success")
	ctx := t.Context()
	if err := run(ctx, cfg); !errors.Is(err, syscall.EADDRINUSE) {
		t.Fatalf("occupied: %v", err)
	}
	check(t, l.Close())
	stop := startService(t, cfg)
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
	index := request(t, "GET", origin+"/", "", 200)
	if !strings.Contains(index, "Tasq Agent") || request(t, "GET", origin+"/projects/1/tasks/1", "", 200) != index {
		t.Fatal("Agent UI unavailable before tracker startup")
	}
	request(t, "GET", origin+"/api/v1/unknown", "", 404)
	request(t, "GET", origin+"/assets/missing.js", "", 404)
	base := origin + "/api/v1/projects/1/tasks"
	const task = `{"name":"test","instruction":"hello","repeat":false}`
	request(t, "POST", base, task, 500)
	request(t, "GET", origin+"/api/v1/projects", "", 502)
	request(t, "GET", origin+"/api/v1/tasks", "", 502)
	installTrackerStub(t, cfg.BinDir)
	if got := request(t, "GET", origin+"/api/v1/projects", "", 200); strings.TrimSpace(got) != `[{"id":1,"key":"demo","name":"Demo"}]` {
		t.Fatal(got)
	}
	if got := request(t, "GET", origin+"/api/v1/tasks", "", 200); !strings.Contains(got, `"status":"skipped"`) {
		t.Fatal(got)
	}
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
	deadline := time.Now().Add(6 * time.Second)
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
	stop()
	state, err = config.ReadState()
	check(t, err)
	if state.Agent != nil {
		t.Fatal("agent state still present after shutdown")
	}
	if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("child still alive: %v", err)
	}
}

func TestServiceProviderFailures(t *testing.T) {
	for _, tc := range []struct{ mode, want string }{
		{"auth", "Codex authentication failed (401)"},
		{"model", "turn/start: Codex model not supported"},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			home, cfg, l := serviceConfig(t, tc.mode)
			installTrackerStub(t, cfg.BinDir)
			logs, err := os.CreateTemp(t.TempDir(), "agent.log")
			check(t, err)
			previous, stderr := log.Writer(), os.Stderr
			os.Stderr = logs
			log.SetOutput(logs)
			t.Cleanup(func() {
				log.SetOutput(previous)
				os.Stderr = stderr
				check(t, logs.Close())
			})
			check(t, l.Close())
			stop := startService(t, cfg)
			base := "http://" + cfg.Addr + "/api/v1/projects/1/tasks"
			created := request(t, "POST", base, `{"name":"test","instruction":"hello","repeat":false}`, 201)
			var task struct{ ID int64 }
			check(t, json.Unmarshal([]byte(created), &task))
			verifyFailureHistory(t, fmt.Sprintf("%s/%d/runs", base, task.ID), tc.want)
			stop()
			output, err := os.ReadFile(logs.Name())
			check(t, err)
			if !bytes.Contains(output, []byte("agent listening")) {
				t.Error("agent log capture failed")
			}
			if bytes.Contains(output, []byte(dummyToken)) {
				t.Error("credential leaked in agent logs")
			}
			db, err := store.Open(t.Context(), config.AgentDBPath(home))
			check(t, err)
			defer db.Close()
			runs, err := db.Runs(t.Context(), 1, task.ID)
			check(t, err)
			data, err := json.Marshal(runs)
			check(t, err)
			if bytes.Contains(data, []byte(dummyToken)) {
				t.Fatal("credential leaked in stored run")
			}
			if len(runs) != 1 {
				t.Fatalf("expected one persisted run, got %d", len(runs))
			}
			run := runs[0]
			if run.Status != "failed" || run.FinishedAt == nil || run.FinalAnswer != nil || run.Error == nil || *run.Error != tc.want {
				t.Fatalf("unexpected persisted run: %s", data)
			}
		})
	}
}

func verifyFailureHistory(t *testing.T, url, want string) {
	t.Helper()
	deadline := time.Now().Add(6 * time.Second)
	for {
		history := request(t, "GET", url, "", 200)
		if strings.Contains(history, dummyToken) {
			t.Fatal("credential leaked in run history")
		}
		var runs []struct {
			Status, Error string
			FinishedAt    string `json:"finished_at"`
		}
		check(t, json.Unmarshal([]byte(history), &runs))
		if len(runs) == 1 && runs[0].FinishedAt != "" {
			if runs[0].Status != "failed" || runs[0].Error != want {
				t.Fatalf("unexpected history: %s", history)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("run did not finish: %s", history)
		}
		time.Sleep(50 * time.Millisecond)
	}
}
