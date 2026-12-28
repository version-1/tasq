package codex

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

var ErrDisconnected = errors.New("codex app-server disconnected")

type message struct {
	ID     json.RawMessage
	Method string
	Params json.RawMessage
	Result json.RawMessage
	Error  *struct{ Message string }
}

// All routing state belongs to one generation of the server.
type process struct {
	cmd                 *exec.Cmd
	stdout              io.ReadCloser
	writes              chan any
	done, reaped, ready chan struct{}
	initErr             error
	timeout             time.Duration
	stopOnce            sync.Once
	lifetime            context.Context
	cancel              context.CancelFunc

	mu      sync.Mutex
	next    int64
	pending map[string]chan message
	loaded  map[string]owner
	streams map[string]*stream
}

func launch(cmd *exec.Cmd, timeout time.Duration) (*process, error) {
	if cmd == nil {
		return nil, ErrIsolation
	}
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		in.Close()
		return nil, err
	}
	if err = cmd.Start(); err != nil {
		return nil, err
	}
	p := &process{
		cmd: cmd, stdout: out, timeout: timeout,
		writes:  make(chan any),
		done:    make(chan struct{}),
		reaped:  make(chan struct{}),
		ready:   make(chan struct{}),
		pending: make(map[string]chan message),
		loaded:  make(map[string]owner),
		streams: make(map[string]*stream),
	}
	p.lifetime, p.cancel = context.WithCancel(context.Background())
	go p.read(out)
	go p.write(in)
	go p.initialize()
	return p, nil
}

func (p *process) stop() {
	p.stopOnce.Do(func() {
		p.cancel()
		close(p.done)
		_ = p.cmd.Process.Kill()
		_ = p.stdout.Close()
	})
}

func (p *process) initialize() {
	defer close(p.ready)
	ctx, cancel := context.WithTimeout(context.Background(), p.timeout)
	defer cancel()
	p.initErr = p.call(ctx, "initialize", map[string]any{
		"capabilities": map[string]bool{"experimentalApi": true},
		"clientInfo":   map[string]string{"name": "tasq-agent", "version": "0.1.0"},
	}, nil)
	if p.initErr == nil {
		p.initErr = p.send(ctx, map[string]any{"method": "initialized", "params": struct{}{}})
	}
	if p.initErr != nil {
		p.stop()
	}
}

func (p *process) write(in io.WriteCloser) {
	defer in.Close()
	enc := json.NewEncoder(in)
	for {
		select {
		case <-p.done:
			return
		case frame := <-p.writes:
			if enc.Encode(frame) != nil {
				p.stop()
				return
			}
		}
	}
}

func (p *process) read(out io.Reader) {
	defer func() {
		p.stop()
		_ = p.cmd.Wait()
		close(p.reaped)
	}()
	scanner := bufio.NewScanner(out)
	scanner.Buffer(nil, 16<<20)
	for scanner.Scan() {
		var m message
		if json.Unmarshal(scanner.Bytes(), &m) != nil {
			return
		}
		switch {
		case m.Method == "":
			p.mu.Lock()
			ch := p.pending[string(m.ID)]
			delete(p.pending, string(m.ID))
			p.mu.Unlock()
			if ch != nil {
				ch <- m
			}
		case len(m.ID) > 0:
			if !p.routeTool(m) {
				p.reject(m.ID)
			}
		default:
			p.notify(m)
		}
	}
}

func (p *process) send(ctx context.Context, frame any) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-p.done:
		return ErrDisconnected
	case p.writes <- frame:
		return nil
	}
}

func (p *process) call(ctx context.Context, method string, params any, result any) error {
	ctx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()
	ch := make(chan message, 1)
	p.mu.Lock()
	p.next++
	id := strconv.FormatInt(p.next, 10)
	p.pending[id] = ch
	p.mu.Unlock()
	defer func() { p.mu.Lock(); delete(p.pending, id); p.mu.Unlock() }()
	if err := p.send(ctx, map[string]any{"id": json.RawMessage(id), "method": method, "params": params}); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-p.done:
		return ErrDisconnected
	case reply := <-ch:
		if reply.Error != nil {
			return fmt.Errorf("%s: %w", method, providerError(reply.Error.Message))
		}
		if len(reply.Result) == 0 {
			return fmt.Errorf("%s: missing result", method)
		}
		if result != nil {
			return json.Unmarshal(reply.Result, result)
		}
		return nil
	}
}

// Provider diagnostics may contain credentials and Run errors are persisted.
func providerError(message string) error {
	switch {
	case strings.Contains(message, "401 Unauthorized"):
		return errors.New("Codex authentication failed (401)")
	case strings.Contains(message, "not supported") && strings.Contains(message, "model"):
		return errors.New("Codex model not supported")
	default:
		return errors.New("Codex request failed")
	}
}
