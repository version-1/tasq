package entity

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
)

// Settings stores only explicit values. A missing key inherits from the parent.
type Settings map[string]json.RawMessage

type SettingsView struct {
	Overrides Settings `json:"overrides"`
	Effective Settings `json:"effective"`
}

func DefaultSettings(home string) Settings {
	root, _ := json.Marshal(filepath.Join(home, "projects"))
	return Settings{
		"managed_root":          root,
		"branch_template":       json.RawMessage(`"tasq/{project_slug}/issue-{issue_id}"`),
		"retention_days":        json.RawMessage("7"),
		"model":                 json.RawMessage(`""`),
		"reasoning_effort":      json.RawMessage(`""`),
		"prompt":                json.RawMessage(`""`),
		"base":                  json.RawMessage(`""`),
		"max_concurrent_agents": json.RawMessage("10"),
		"read_timeout_ms":       json.RawMessage("5000"),
		"turn_timeout_ms":       json.RawMessage("3600000"),
		"stall_timeout_ms":      json.RawMessage("300000"),
		"hook_timeout_ms":       json.RawMessage("60000"),
		"after_create":          json.RawMessage(`""`),
		"before_run":            json.RawMessage(`""`),
		"after_run":             json.RawMessage(`""`),
		"before_remove":         json.RawMessage(`""`),
	}
}

func (patch Settings) Apply(to Settings, global bool) error {
	for key, raw := range patch {
		if !validSetting(key, raw, global) {
			return fmt.Errorf("invalid setting %q", key)
		}
		if string(raw) == "null" {
			delete(to, key)
		} else {
			to[key] = raw
		}
	}
	return nil
}

func validSetting(key string, raw json.RawMessage, global bool) bool {
	clear := string(raw) == "null"
	var n int32
	var s string
	switch key {
	case "retention_days":
		return global && (clear || json.Unmarshal(raw, &n) == nil && n >= 0 && n <= 106751)
	case "stall_timeout_ms":
		// Non-positive values disable stall detection.
		return clear || json.Unmarshal(raw, &n) == nil
	case "max_concurrent_agents", "read_timeout_ms", "turn_timeout_ms", "hook_timeout_ms":
		return clear || json.Unmarshal(raw, &n) == nil && n > 0
	}
	if json.Unmarshal(raw, &s) != nil || strings.ContainsRune(s, 0) {
		return false
	}
	switch key {
	case "branch_template":
		branch := strings.NewReplacer("{issue_id}", "1", "{project_slug}", "demo").Replace(s)
		return global && (clear || strings.Contains(s, "{issue_id}") && !strings.ContainsAny(branch, "{}") && ValidBase(branch))
	case "managed_root":
		return global && (clear || filepath.IsAbs(s) && filepath.Clean(s) != "/")
	case "base":
		return clear || s != "" && ValidBase(s)
	case "model":
		return clear || strings.TrimSpace(s) != ""
	case "reasoning_effort":
		switch s {
		case "none", "minimal", "low", "medium", "high", "xhigh":
			return true
		}
		return clear
	case "prompt", "after_create", "before_run", "after_run", "before_remove":
		return true
	}
	return false
}
