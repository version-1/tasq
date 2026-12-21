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
	Params struct {
		ThreadID, TurnID string
		Ephemeral        *bool
		Input            []struct{ Text string }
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
	var threads, turns int
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		var r request
		if json.Unmarshal(scanner.Bytes(), &r) != nil {
			os.Exit(2)
		}
		fmt.Fprintln(log, r.Method, r.Params.ThreadID, r.Params.TurnID)
		switch r.Method {
		case "initialize":
			r.reply(object{})
		case "initialized":
			continue
		case "thread/start":
			if r.Params.Ephemeral == nil || *r.Params.Ephemeral {
				os.Exit(3)
			}
			threads++
			r.reply(object{"thread": object{"id": fmt.Sprintf("thread%d", threads)}})
		case "thread/resume":
			r.reply(object{"thread": object{"id": r.Params.ThreadID}})
		case "thread/archive":
			r.reply(object{})
		case "turn/interrupt":
			r.reply(object{})
			if waiting.id != "" {
				waiting.answer()
				waiting.finish()
			}
		case "turn/start":
			turns++
			f := fakeTurn{r, fmt.Sprintf("turn%d", turns), r.Params.Input[0].Text}
			switch f.text {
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
				f.event("turn/completed", object{"turn": object{"id": f.id, "status": "failed", "error": object{"message": "failed turn"}}})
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
