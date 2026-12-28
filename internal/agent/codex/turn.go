package codex

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

type Event struct {
	Method string
	Params json.RawMessage
}

type notification struct {
	Event
	call             *toolCall
	ThreadID, TurnID string
	Turn             struct {
		ID, Status string
		Error      *struct{ Message string }
	}
	Item      struct{ Type, Text, Phase string }
	Error     *struct{ Message string }
	WillRetry bool
}

// Subscribe before turn/start. Hold early events until its response supplies
// the turn ID. Never block the process reader on a Run's consumer.
type stream struct {
	wake  chan struct{}
	queue []notification
}

func (p *process) notify(m message) {
	var n notification
	if json.Unmarshal(m.Params, &n) != nil {
		return
	}
	n.Event = Event{m.Method, m.Params}
	if n.TurnID == "" {
		n.TurnID = n.Turn.ID
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if m.Method == "thread/closed" {
		delete(p.loaded, n.ThreadID)
	}
	s := p.streams[n.ThreadID]
	if s == nil || n.TurnID == "" && m.Method != "thread/closed" {
		return
	}
	s.enqueue(n)
}

func (s *stream) enqueue(n notification) {
	s.queue = append(s.queue, n)
	if len(s.queue) == 1 {
		s.signal()
	}
}

func (s *stream) signal() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (p *process) turn(ctx context.Context, thread string, r RunRequest) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	s := &stream{wake: make(chan struct{}, 1)}
	p.mu.Lock()
	if p.loaded[thread] != r.owner() || p.streams[thread] != nil {
		p.mu.Unlock()
		return "", ErrThread
	}
	p.streams[thread] = s
	p.mu.Unlock()
	defer func() {
		p.mu.Lock()
		delete(p.streams, thread)
		pending := s.queue
		p.mu.Unlock()
		for _, n := range pending {
			if n.call != nil {
				p.reject(n.call.id)
			}
		}
	}()
	var response struct{ Turn struct{ ID string } }
	// Once submitted, obtain the ID even if cancelled during the RPC so we
	// can interrupt exactly this turn. The RPC timeout still applies.
	params := map[string]any{
		"threadId": thread, "environments": []string{},
		"input": []map[string]string{{"type": "text", "text": r.Instruction}},
	}
	if r.Model != "" {
		params["model"] = r.Model
	}
	if r.ReasoningEffort != "" {
		params["effort"] = r.ReasoningEffort
	}
	err := p.call(context.WithoutCancel(ctx), "turn/start", params, &response)
	if err != nil {
		return "", err
	}
	turn := response.Turn.ID
	if turn == "" {
		return "", errors.New("missing turn ID")
	}
	seen := map[string]bool{}
	var answer string
	for {
		select {
		case <-ctx.Done():
			err := p.call(context.WithoutCancel(ctx), "turn/interrupt", map[string]string{"threadId": thread, "turnId": turn}, nil)
			return "", errors.Join(ctx.Err(), err)
		case <-p.done:
			return "", ErrDisconnected
		case <-s.wake:
			p.mu.Lock()
			n := s.queue[0]
			s.queue = s.queue[1:]
			if len(s.queue) > 0 {
				s.signal()
			}
			p.mu.Unlock()
			if n.call != nil {
				p.handleTool(ctx, r, thread, turn, n.call, seen)
				continue
			}
			if ctx.Err() != nil {
				continue
			}
			if n.Method == "thread/closed" {
				return "", ErrThread
			}
			if n.TurnID != turn || n.Turn.ID != "" && n.Turn.ID != turn {
				continue
			}
			if r.Notify != nil {
				r.Notify(n.Event)
			}
			switch n.Method {
			case "item/completed":
				if n.Item.Type == "agentMessage" && n.Item.Phase != "commentary" {
					answer = n.Item.Text
				}
			case "error":
				if !n.WillRetry && n.Error != nil {
					return "", errors.New(n.Error.Message)
				}
			case "turn/completed":
				if n.Turn.Error != nil {
					return "", errors.New(n.Turn.Error.Message)
				}
				if n.Turn.Status != "completed" {
					return "", fmt.Errorf("turn ended with status %q", n.Turn.Status)
				}
				if answer == "" {
					return "", errors.New("turn completed without a final answer")
				}
				return answer, nil
			}
		}
	}
}
