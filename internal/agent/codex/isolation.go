package codex

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/mod/semver"
)

var ErrIsolation = errors.New("cannot verify isolated Codex thread")

const minimumCLI = "0.179.0"

func verifyCLI(raw json.RawMessage) error {
	var version string
	detected := "<invalid>"
	if len(raw) == 0 || string(raw) == "null" {
		detected = "<missing>"
	} else if json.Unmarshal(raw, &version) == nil {
		v := "v" + version
		// x/mod also accepts abbreviated versions. Require all three components.
		core, _, _ := strings.Cut(version, "-")
		core, _, _ = strings.Cut(core, "+")
		if semver.IsValid(v) && strings.Count(core, ".") == 2 {
			if semver.Compare(v, "v"+minimumCLI) >= 0 {
				return nil
			}
			// Keep untrusted prerelease and build identifiers out of Run errors.
			detected = core
			if semver.Prerelease(v) != "" {
				detected += "-<prerelease>"
			}
		}
	}
	return fmt.Errorf("%w: cliVersion requires >= %s, detected %s", ErrIsolation, minimumCLI, detected)
}

type owner struct{ agent, project int64 }

func (r RunRequest) owner() owner { return owner{r.AgentID, r.Tools.ProjectID()} }

func catalog() []any {
	props := map[string]any{
		"operation":      map[string]any{"type": "string", "enum": []string{"project.get", "issue.list", "issue.get", "issue.create", "issue.update", "comment.list", "comment.add"}},
		"issueId":        map[string]string{"type": "integer"},
		"dependency_ids": map[string]any{"type": "array", "items": map[string]string{"type": "integer"}},
	}
	for _, key := range []string{"title", "description", "status", "priority", "assignee", "body", "type"} {
		props[key] = map[string]string{"type": "string"}
	}
	return []any{map[string]any{"type": "function", "name": "tq", "description": "Manage the current project. Supply issueId for issue.get, issue.update and comments, title for issue.create, body for comment.add.",
		"inputSchema": map[string]any{"type": "object", "properties": props, "required": []string{"operation"}, "additionalProperties": false}}}
}

func (p *process) thread(ctx context.Context, r RunRequest) (string, error) {
	if r.ThreadID != "" {
		p.mu.Lock()
		current, loaded := p.loaded[r.ThreadID]
		p.mu.Unlock()
		if loaded {
			if current != r.owner() {
				return "", ErrThread
			}
			return r.ThreadID, nil
		}
		// Ephemeral threads die with the process. Only thread/start can
		// attest isolation, and the replacement must be saved before use.
		if r.Bind == nil {
			return "", ErrThread
		}
	}
	params := map[string]any{
		"isolatedDynamicTools": true, "dynamicTools": catalog(), "ephemeral": true,
		"environments": []string{}, "approvalPolicy": "never", "sandbox": "read-only",
		"baseInstructions":      "You manage issues for a single project.",
		"developerInstructions": "Use only the supplied tq function.",
	}
	var response struct {
		IsolatedDynamicTools bool
		ApprovalPolicy       string
		Sandbox              struct {
			Type          string
			NetworkAccess *bool
		}
		Thread struct {
			ID           string
			CLIVersion   json.RawMessage
			Ephemeral    bool
			Environments []json.RawMessage
		}
	}
	if err := p.call(ctx, "thread/start", params, &response); err != nil {
		return "", err
	}
	t := response.Thread
	if err := verifyCLI(t.CLIVersion); err != nil {
		return "", err
	}
	switch {
	case !response.IsolatedDynamicTools:
		return "", fmt.Errorf("%w: isolatedDynamicTools must be true", ErrIsolation)
	case !t.Ephemeral:
		return "", fmt.Errorf("%w: thread.ephemeral must be true", ErrIsolation)
	case t.Environments == nil || len(t.Environments) != 0:
		return "", fmt.Errorf("%w: thread.environments must be an empty array", ErrIsolation)
	case response.ApprovalPolicy != "never":
		return "", fmt.Errorf("%w: approvalPolicy must be never", ErrIsolation)
	case response.Sandbox.Type != "readOnly":
		return "", fmt.Errorf("%w: sandbox.type must be readOnly", ErrIsolation)
	case response.Sandbox.NetworkAccess == nil || *response.Sandbox.NetworkAccess:
		return "", fmt.Errorf("%w: sandbox.networkAccess must be false", ErrIsolation)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if t.ID == "" || t.ID == r.ThreadID || p.loaded[t.ID].agent != 0 {
		return "", ErrThread
	}
	p.loaded[t.ID] = r.owner()
	return t.ID, nil
}

type toolCall struct {
	id                             json.RawMessage
	ThreadID, TurnID, CallID, Tool string
	Namespace                      *string
	Arguments                      json.RawMessage
}

// The server supplies routing metadata. Never derive authority from arguments.
func (p *process) routeTool(m message) bool {
	c := &toolCall{id: m.ID}
	if m.Method != "item/tool/call" || json.Unmarshal(m.Params, c) != nil ||
		c.Tool != "tq" || c.Namespace != nil || c.CallID == "" || c.TurnID == "" {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	s := p.streams[c.ThreadID]
	if s == nil || p.loaded[c.ThreadID].agent == 0 {
		return false
	}
	s.enqueue(notification{call: c})
	return true
}

func (p *process) handleTool(ctx context.Context, r RunRequest, thread, turn string, c *toolCall, seen map[string]bool) {
	p.mu.Lock()
	valid := p.loaded[thread] == r.owner()
	p.mu.Unlock()
	if !valid || c.ThreadID != thread || c.TurnID != turn || seen[c.CallID] || p.lifetime.Err() != nil || ctx.Err() != nil {
		p.reject(c.id)
		return
	}
	seen[c.CallID] = true
	ctx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()
	stop := context.AfterFunc(p.lifetime, cancel)
	defer stop()
	data, err := r.Tools.Execute(ctx, c.Arguments)
	text := string(data)
	if err != nil {
		text = "operation denied"
	}
	p.reply(c.id, "result", map[string]any{"success": err == nil, "contentItems": []any{map[string]string{"type": "inputText", "text": text}}})
}

func (p *process) reject(id json.RawMessage) {
	p.reply(id, "error", map[string]any{"code": -32601, "message": "request denied"})
}

func (p *process) reply(id json.RawMessage, key string, value any) {
	ctx, cancel := context.WithTimeout(context.Background(), p.timeout)
	defer cancel()
	if p.send(ctx, map[string]any{"id": id, key: value}) != nil {
		p.stop()
	}
}
