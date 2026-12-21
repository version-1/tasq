// Package codex manages a shared stdio app-server for the Agent service.
package codex

import (
	"context"
	"errors"
	"sync"
	"time"
)

var (
	ErrBusy   = errors.New("agent already running")
	ErrClosed = errors.New("codex client closed")
	ErrThread = errors.New("invalid or conflicting thread")
)

type Client struct {
	mu      sync.Mutex
	command []string
	timeout time.Duration
	server  *process
	busy    map[int64]bool
	closed  bool
}

// New starts the command lazily. The timeout bounds individual RPCs.
// Use the Run context for the whole turn's deadline.
func New(timeout time.Duration, command ...string) *Client {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	if len(command) == 0 {
		command = []string{"codex", "app-server"}
	}
	return &Client{command: append([]string(nil), command...), timeout: timeout, busy: make(map[int64]bool)}
}

func (c *Client) Close() error {
	c.mu.Lock()
	c.closed = true
	p := c.server
	c.mu.Unlock()
	if p != nil {
		p.stop()
		<-p.reaped
	}
	return nil
}

func (c *Client) connect(ctx context.Context) (*process, error) {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil, ErrClosed
	}
	if c.server != nil {
		select {
		case <-c.server.done:
			<-c.server.reaped
			c.server = nil
		default:
		}
	}
	if c.server == nil {
		var err error
		c.server, err = launch(c.command, c.timeout)
		if err != nil {
			c.mu.Unlock()
			return nil, err
		}
	}
	p := c.server
	c.mu.Unlock()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-p.ready:
		return p, p.initErr
	}
}

func (c *Client) claim(agent int64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if agent <= 0 {
		return errors.New("invalid agent ID")
	}
	if c.busy[agent] {
		return ErrBusy
	}
	c.busy[agent] = true
	return nil
}

func (c *Client) release(agent int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.busy, agent)
}

// RunRequest carries the authoritative Session binding. An empty ThreadID
// always starts fresh. Bind persists a new ID before submitting instructions.
// Callbacks run synchronously on the caller, never on the shared reader.
type RunRequest struct {
	AgentID     int64
	ThreadID    string
	Instruction string
	Bind        func(string) error
	Notify      func(Event)
}

func (c *Client) Run(ctx context.Context, r RunRequest) (string, error) {
	if err := c.claim(r.AgentID); err != nil {
		return "", err
	}
	defer c.release(r.AgentID)
	p, err := c.connect(ctx)
	if err != nil {
		return "", err
	}
	id, err := p.thread(ctx, r)
	if err != nil {
		return "", err
	}
	if id != r.ThreadID && r.Bind != nil {
		if err = r.Bind(id); err != nil {
			return "", err
		}
	}
	return p.turn(ctx, id, r)
}

func (p *process) thread(ctx context.Context, r RunRequest) (string, error) {
	method := "thread/start"
	params := map[string]any{"ephemeral": false}
	if r.ThreadID != "" {
		p.mu.Lock()
		owner := p.loaded[r.ThreadID]
		p.mu.Unlock()
		if owner == r.AgentID {
			return r.ThreadID, nil
		}
		if owner != 0 {
			return "", ErrThread
		}
		method = "thread/resume"
		params = map[string]any{"threadId": r.ThreadID}
	}
	var response struct{ Thread struct{ ID string } }
	if err := p.call(ctx, method, params, &response); err != nil {
		return "", err
	}
	id := response.Thread.ID
	p.mu.Lock()
	defer p.mu.Unlock()
	if id == "" || p.loaded[id] != 0 || r.ThreadID != "" && id != r.ThreadID {
		return "", ErrThread
	}
	p.loaded[id] = r.AgentID
	return id, nil
}

// Archive is for the disposal queue after durable detachment. Upstream
// archive is not physical deletion and cannot guarantee erasure.
func (c *Client) Archive(ctx context.Context, agent int64, id string) error {
	if id == "" {
		return ErrThread
	}
	if err := c.claim(agent); err != nil {
		return err
	}
	defer c.release(agent)
	p, err := c.connect(ctx)
	if err != nil {
		return err
	}
	p.mu.Lock()
	if owner := p.loaded[id]; owner != 0 && owner != agent {
		p.mu.Unlock()
		return ErrThread
	}
	delete(p.loaded, id)
	p.mu.Unlock()
	return p.call(ctx, "thread/archive", map[string]string{"threadId": id}, nil)
}
