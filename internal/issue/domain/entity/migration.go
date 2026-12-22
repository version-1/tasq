package entity

import (
	"encoding/json"
	"slices"
)

type MigrationRequest struct {
	Location string `json:"location"`
	Remote   string `json:"remote"`
	DryRun   bool   `json:"dryRun"`
}

type MigrationReport struct {
	Converted []string `json:"converted"`
	Skipped   []string `json:"skipped"`
}

var workflowFields = map[string]string{
	"agent.max_concurrent_agents": "max_concurrent_agents",
	"codex.model":                 "model",
	"codex.reasoning_effort":      "reasoning_effort",
	"codex.read_timeout_ms":       "read_timeout_ms",
	"codex.turn_timeout_ms":       "turn_timeout_ms",
	"codex.stall_timeout_ms":      "stall_timeout_ms",
	"hooks.timeout_ms":            "hook_timeout_ms",
	"hooks.after_create":          "after_create",
	"hooks.before_run":            "before_run",
	"hooks.after_run":             "after_run",
	"hooks.before_remove":         "before_remove",
}

// ImportWorkflow only fills missing overrides. Never return prompt or hook contents.
func (s Settings) ImportWorkflow(front Settings, body string) MigrationReport {
	report := MigrationReport{Converted: []string{}, Skipped: []string{}}
	add := func(path, key string, value json.RawMessage) {
		if _, exists := s[key]; exists || key == "" || string(value) == "null" || !validSetting(key, value, false) {
			report.Skipped = append(report.Skipped, path)
			return
		}
		s[key] = value
		report.Converted = append(report.Converted, path+" -> "+key)
	}
	if body != "" {
		raw, _ := json.Marshal(body)
		add("body", "prompt", raw)
	}
	for section, raw := range front {
		var fields Settings
		if json.Unmarshal(raw, &fields) != nil || len(fields) == 0 {
			report.Skipped = append(report.Skipped, section)
			continue
		}
		for name, value := range fields {
			path := section + "." + name
			add(path, workflowFields[path], value)
		}
	}
	slices.Sort(report.Converted)
	slices.Sort(report.Skipped)
	return report
}
