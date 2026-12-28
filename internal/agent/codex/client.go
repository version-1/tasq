// Package codex manages a shared stdio app-server for the Agent service.
package codex

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/version-1/tasq/internal/agent/tools"
)

var (
	ErrBusy   = errors.New("agent already running")
	ErrClosed = errors.New("codex client closed")
	ErrThread = errors.New("invalid or conflicting thread")
)

type Client struct {
	mu      sync.Mutex
	command func() *exec.Cmd
	timeout time.Duration
	server  *process
	busy    map[int64]bool
	closed  bool
}

// New starts the command lazily. The timeout bounds individual RPCs.
// Use the Run context for the whole turn's deadline.
func New(timeout time.Duration, workDir string) *Client {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &Client{timeout: timeout, busy: make(map[int64]bool), command: func() *exec.Cmd {
		if !filepath.IsAbs(workDir) {
			return nil
		}
		home := os.Getenv("HOME")
		codexHome := os.Getenv("CODEX_HOME")
		if codexHome == "" {
			if !filepath.IsAbs(home) {
				return nil
			}
			codexHome = filepath.Join(home, ".codex")
		}
		// Resolve relative paths before changing the child working directory.
		codexHome, err := filepath.Abs(codexHome)
		if err != nil {
			return nil
		}
		cmd := exec.Command("codex", "app-server")
		cmd.Dir = workDir
		cmd.Env = []string{"CODEX_HOME=" + codexHome}
		if filepath.IsAbs(home) {
			cmd.Env = append(cmd.Env, "HOME="+home)
		}
		return cmd
	}}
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
		c.server, err = launch(c.command(), c.timeout)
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
	AgentID         int64
	Tools           *tools.Executor
	ThreadID        string
	Instruction     string
	Model           string
	ReasoningEffort string
	Bind            func(string) error
	Notify          func(Event)
}

func (c *Client) Run(ctx context.Context, r RunRequest) (string, error) {
	if err := c.claim(r.AgentID); err != nil {
		return "", err
	}
	defer c.release(r.AgentID)
	if r.Tools == nil || r.Tools.ProjectID() <= 0 {
		return "", tools.ErrDenied
	}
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
			p.detach(id)
			return "", err
		}
	}
	return p.turn(ctx, id, r)
}

// Dispose resolves the owner of a detached Session even after Task deletion.
// Only trusted pending disposal records may supply the thread ID.
func (c *Client) Dispose(ctx context.Context, id string) error {
	c.mu.Lock()
	p := c.server
	c.mu.Unlock()
	if p == nil {
		return nil
	}
	p.mu.Lock()
	owner, ok := p.loaded[id]
	p.mu.Unlock()
	if !ok {
		return nil
	}
	return c.Archive(ctx, owner.agent, id)
}

// Archive detaches a live ephemeral thread. A lost process has no rollout to archive.
func (c *Client) Archive(ctx context.Context, agent int64, id string) error {
	if id == "" {
		return ErrThread
	}
	if err := c.claim(agent); err != nil {
		return err
	}
	defer c.release(agent)
	c.mu.Lock()
	p := c.server
	c.mu.Unlock()
	if p == nil {
		return nil
	}
	p.mu.Lock()
	owner, ok := p.loaded[id]
	p.mu.Unlock()
	if !ok {
		return nil
	}
	if owner.agent != agent {
		return ErrThread
	}
	if err := p.call(ctx, "thread/unsubscribe", map[string]string{"threadId": id}, nil); err != nil {
		return err
	}
	p.detach(id)
	return nil
}

func (p *process) detach(id string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.loaded, id)
}
