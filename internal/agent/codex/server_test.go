package codex

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

type object = map[string]any
type request struct {
	ID     int
	Method string
	Error  *struct{ Code int }
	Result *struct {
		Success      bool
		ContentItems []struct{ Text string }
	}
	Params struct {
		ThreadID, TurnID     string
		Model, Effort        string
		Ephemeral            *bool
		IsolatedDynamicTools bool
		DynamicTools         []struct{ Name string }
		Environments         []string
		Input                []struct{ Text string }
	}
}

type fakeTurn struct {
	request
	id, text string
}

func send(frame object) {
	if err := json.NewEncoder(os.Stdout).Encode(frame); err != nil {
		panic(err)
	}
}

func (r request) reply(result object) {
	send(object{"id": r.ID, "result": result})
}

func (f fakeTurn) accept() {
	f.reply(object{"turn": object{"id": f.id}})
}

func (f fakeTurn) event(method string, params object) {
	params["threadId"] = f.Params.ThreadID
	if method != "turn/completed" {
		params["turnId"] = f.id
	}
	send(object{"method": method, "params": params})
}

func (f fakeTurn) answer() {
	f.event("item/completed", object{"item": object{"type": "agentMessage", "phase": "final_answer", "text": f.Params.ThreadID + "/" + f.text}})
}

func (f fakeTurn) finish() {
	f.event("turn/completed", object{"turn": object{"id": f.id, "status": "completed"}})
}

// TestServer runs in a separate process with real stdin/stdout pipes.
func TestServer(t *testing.T) {
	if os.Getenv("TASQ_TEST_CODEX") == "" {
		return
	}
	log, err := os.OpenFile(os.Getenv("TASQ_TEST_CODEX"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		panic(err)
	}
	var first, waiting fakeTurn
	var threads, turns, replies int
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		var r request
		if json.Unmarshal(scanner.Bytes(), &r) != nil {
			os.Exit(2)
		}
		fmt.Fprintln(log, r.Method, r.Params.ThreadID, r.Params.TurnID)
		switch r.Method {
		case "":
			replies++
			switch r.ID {
			case 101, 102, 103, 104, 105, 107:
				if r.Error == nil || r.Error.Code != -32601 {
					os.Exit(6)
				}
			case 106:
				if r.Result == nil || r.Result.Success {
					os.Exit(7)
				}
			default:
				os.Exit(8)
			}
			if replies == 7 {
				first.answer()
				first.finish()
				waiting.answer()
				waiting.finish()
			}
		case "initialize":
			r.reply(object{})
		case "initialized":
			continue
		case "thread/start":
			if r.Params.Ephemeral == nil || !*r.Params.Ephemeral || !r.Params.IsolatedDynamicTools || len(r.Params.DynamicTools) != 1 || r.Params.DynamicTools[0].Name != "tq" || r.Params.Environments == nil || len(r.Params.Environments) > 0 {
				os.Exit(3)
			}
			threads++
			thread := object{
				"id": fmt.Sprintf("thread%d", threads), "ephemeral": true,
				"cliVersion": "0.180.0", "environments": []string{},
			}
			sandbox := object{"type": "readOnly", "networkAccess": false}
			result := object{"isolatedDynamicTools": true, "approvalPolicy": "never", "sandbox": sandbox, "thread": thread}
			switch os.Getenv("TASQ_TEST_UNSAFE") {
			case "missing":
				delete(result, "isolatedDynamicTools")
			case "version":
				thread["cliVersion"] = "0.99.0"
			case "absent":
				delete(thread, "cliVersion")
			case "invalid":
				thread["cliVersion"] = "secret-token"
			case "absent-network":
				delete(sandbox, "networkAccess")
			case "absent-env":
				delete(thread, "environments")
			case "environment":
				thread["environments"] = []string{"local"}
			case "network":
				sandbox["networkAccess"] = true
			case "approval":
				result["approvalPolicy"] = "on-request"
			case "writable":
				sandbox["type"] = "workspaceWrite"
			case "persistent":
				thread["ephemeral"] = false
			}
			r.reply(result)
		case "thread/unsubscribe":
			r.reply(object{})
		case "turn/interrupt":
			r.reply(object{})
			if waiting.id != "" {
				waiting.answer()
				waiting.finish()
			}
		case "turn/start":
			fmt.Fprintln(log, "settings", r.Params.Model, r.Params.Effort)
			turns++
			f := fakeTurn{r, fmt.Sprintf("turn%d", turns), r.Params.Input[0].Text}
			switch f.text {
			case "probe":
				if first.id == "" {
					first = f
					continue
				}
				waiting = f
				call := func(id int, method, thread, turn, tool string, args object) {
					send(object{"id": id, "method": method, "params": object{"threadId": thread, "turnId": turn, "callId": fmt.Sprint(id), "tool": tool, "arguments": args}})
				}
				valid := object{"operation": "project.get"}
				call(101, "item/tool/call", first.Params.ThreadID, f.id, "tq", valid)
				call(102, "item/tool/call", f.Params.ThreadID, first.id, "tq", valid)
				call(103, "item/tool/call", "missing", first.id, "tq", valid)
				call(104, "item/tool/call", f.Params.ThreadID, f.id, "exec_command", valid)
				call(105, "item/commandExecution/requestApproval", f.Params.ThreadID, f.id, "tq", valid)
				call(106, "item/tool/call", first.Params.ThreadID, first.id, "tq", object{"operation": "project.get", "projectId": 2})
				send(object{"id": 107, "method": "item/tool/call", "params": object{
					"threadId": first.Params.ThreadID, "turnId": first.id, "callId": "106", "tool": "tq", "arguments": valid,
				}})
				first.accept()
				f.accept()
			case "delay":
				first = f
			case "release":
				first.accept()
				f.accept()
				f.answer()
				f.finish()
			case "left", "right":
				if first.id == "" {
					first = f
					continue
				}
				f.accept()
				first.answer()
				f.answer()
				first.finish()
				first.accept()
				f.finish()
			case "hold", "peer":
				if f.text == "peer" {
					waiting = f
				}
				f.accept()
				f.event("turn/started", object{})
			case "crash":
				os.Exit(4)
			case "failed":
				f.accept()
				f.event("turn/completed", object{"turn": object{"id": f.id, "status": "failed", "error": object{"message": "401 Unauthorized: Bearer secret-token"}}})
			default:
				f.accept()
				stale := f
				stale.id = "turn0"
				stale.finish()
				f.answer()
				f.event("item/completed", object{"item": object{"type": "agentMessage", "phase": "commentary", "text": "ignore"}})
				f.finish()
			}
		default:
			os.Exit(5)
		}
	}
	os.Exit(0)
}
