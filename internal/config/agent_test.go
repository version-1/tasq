package config

import (
	"testing"
	"time"
)

func TestAgentValidation(t *testing.T) {
	valid := Agent{Addr: "[::1]:37654", TrackerURL: "https://tracker.example:443", BinDir: t.TempDir(), Limit: 1, Timeout: time.Minute, Model: "gpt-5.4", ReasoningEffort: "medium"}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*Agent){
		"public":      func(a *Agent) { a.Addr = "0.0.0.0:37654" },
		"zero port":   func(a *Agent) { a.Addr = "127.0.0.1:0" },
		"scheme":      func(a *Agent) { a.TrackerURL = "file:///tmp" },
		"credentials": func(a *Agent) { a.TrackerURL = "http://user@localhost" },
		"query":       func(a *Agent) { a.TrackerURL = "http://localhost?override" },
		"path":        func(a *Agent) { a.TrackerURL = "http://localhost/api" },
		"port":        func(a *Agent) { a.TrackerURL = "http://localhost:65536" },
		"relative":    func(a *Agent) { a.BinDir = "./bin" },
		"limit":       func(a *Agent) { a.Limit = 0 },
		"timeout":     func(a *Agent) { a.Timeout = -1 },
		"model":       func(a *Agent) { a.Model = "bad model" },
		"effort":      func(a *Agent) { a.ReasoningEffort = "unknown" },
	} {
		a := valid
		change(&a)
		if a.Validate() == nil {
			t.Errorf("%s accepted", name)
		}
	}
}
