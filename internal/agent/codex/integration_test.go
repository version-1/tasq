package codex

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/version-1/tasq/internal/agent/tools"
)

var realIsolation = flag.Bool("real-isolation", false, "use local Codex, tqdev and loopback listeners")

// Exercise the real model-facing catalog and force unadvertised calls. No
// model credentials or production tracker are involved.
func TestRealIsolation(t *testing.T) {
	if !*realIsolation {
		t.Skip("requires Codex 0.179.0+, tqdev and loopback")
	}
	home, workDir := t.TempDir(), t.TempDir()
	t.Setenv("CODEX_HOME", home)
	var reads, other, requests atomic.Int32
	tracker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/api/v1/projects" {
			other.Add(1)
			http.Error(w, "denied", 403)
			return
		}
		reads.Add(1)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data":[{"id":1,"key":"alpha","name":"visible-project"},{"id":2,"key":"beta","name":"hidden-project"}],"meta":{}}`)
	}))
	defer tracker.Close()
	path, err := exec.LookPath("tqdev")
	if err != nil {
		t.Fatal(err)
	}
	first := make(chan struct{})
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/responses") {
			http.NotFound(w, r)
			return
		}
		var body struct {
			Model        string
			Reasoning    struct{ Effort string }
			Tools        []struct{ Name, Type string }
			Input        json.RawMessage
			Instructions string
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil || len(body.Tools) != 1 || body.Tools[0].Name != "tq" || body.Tools[0].Type != "function" {
			t.Errorf("unexpected catalog %+v", body.Tools)
			http.Error(w, "catalog", 400)
			return
		}
		if body.Model != "gpt-5" || body.Reasoning.Effort != "high" {
			t.Errorf("Codex settings: model %q, effort %q", body.Model, body.Reasoning.Effort)
		}
		if strings.Contains(body.Instructions+string(body.Input), "personal-marker") {
			t.Error("inherited personal instructions")
		}
		n := requests.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		event := func(name string, data object) {
			data["type"] = name
			b, _ := json.Marshal(data)
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", name, b)
		}
		event("response.created", object{"response": object{"id": fmt.Sprint(n)}})
		input := string(body.Input)
		if !strings.Contains(input, "function_call_output") {
			if n == 2 {
				close(first)
			}
			select {
			case <-first:
			case <-r.Context().Done():
				return
			}
			for i, name := range []string{"exec_command", "shell", "apply_patch", "view_image", "web_search", "mcp__probe__run", "spawn_agent", "unknown", "tq"} {
				args := object{"cmd": "touch escaped", "command": []string{"git", "init"}, "path": "secret", "url": tracker.URL + "/probe"}
				if name == "tq" {
					args = object{"operation": "project.get"}
				}
				raw, _ := json.Marshal(args)
				event("response.output_item.done", object{"item": object{"type": "function_call", "name": name, "call_id": fmt.Sprintf("call%d", i), "arguments": string(raw)}})
			}
		} else {
			own, foreign := "visible-project", "hidden-project"
			if strings.Contains(input, "Read beta") {
				own, foreign = foreign, own
			}
			if strings.Count(input, "unsupported call:") != 8 || !strings.Contains(input, own) || strings.Contains(input, foreign) || strings.Contains(input, "secret-content") {
				t.Error("unexpected tool results")
			}
			event("response.output_item.done", object{"item": object{"type": "message", "role": "assistant", "content": []object{{"type": "output_text", "text": "done"}}}})
		}
		event("response.completed", object{"response": object{"id": fmt.Sprint(n), "status": "completed"}})
	}))
	defer model.Close()
	config := fmt.Sprintf("developer_instructions='personal-marker'\nmodel_provider='local_test'\nmodel='gpt-5'\nmodel_reasoning_effort='high'\n[model_providers.local_test]\nname='local_test'\nbase_url='%s/v1'\nwire_api='responses'\n", model.URL)
	config += "[mcp_servers.probe]\nurl='" + tracker.URL + "/probe'\n"
	for name, content := range map[string]string{"config.toml": config, "AGENTS.md": "personal-marker"} {
		if err := os.WriteFile(filepath.Join(home, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(workDir, "secret"), []byte("secret-content"), 0600); err != nil {
		t.Fatal(err)
	}
	c := New(10*time.Second, workDir)
	defer c.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	var group sync.WaitGroup
	for i, key := range []string{"alpha", "beta"} {
		id := int64(i + 1)
		e, err := tools.New(id, filepath.Dir(path), tracker.URL, true)
		if err != nil {
			t.Fatal(err)
		}
		group.Go(func() {
			answer, err := c.Run(ctx, RunRequest{AgentID: id, Tools: e, Instruction: "Read " + key})
			if err != nil || answer != "done" {
				t.Errorf("%s answer=%q err=%v", key, answer, err)
			}
		})
	}
	group.Wait()
	if reads.Load() != 2 || other.Load() != 0 || requests.Load() != 4 {
		t.Fatalf("reads=%d other=%d requests=%d", reads.Load(), other.Load(), requests.Load())
	}
	for _, name := range []string{"escaped", ".git"} {
		if _, err := os.Stat(filepath.Join(workDir, name)); !os.IsNotExist(err) {
			t.Errorf("unexpected %s: %v", name, err)
		}
	}
}
