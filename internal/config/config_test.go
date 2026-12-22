package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadIgnoresRemovedOrchestratorEnabledSetting(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(EnvHome, dir)
	loaded, err := Load()
	if err != nil {
		t.Fatalf("load default config: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(ConfigPath(dir)), 0o755); err != nil {
		t.Fatalf("create config directory: %v", err)
	}
	if err := os.WriteFile(ConfigPath(dir), []byte("orchestrator_enabled: false\n"), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
	loaded, err = Load()
	if err != nil {
		t.Fatalf("load disabled config: %v", err)
	}
	if loaded.MaxConcurrentAgents != defaultMaxConcurrentAgents {
		t.Fatalf("MaxConcurrentAgents = %d, want %d", loaded.MaxConcurrentAgents, defaultMaxConcurrentAgents)
	}
}

func TestHomeUsesTQHome(t *testing.T) {
	originalProfile := defaultHomeProfile
	defaultHomeProfile = "preview"
	t.Cleanup(func() { defaultHomeProfile = originalProfile })
	dir := t.TempDir()
	t.Setenv(EnvHome, filepath.Join(dir, "relative"))
	home, err := Home()
	if err != nil {
		t.Fatalf("home: %v", err)
	}
	if !filepath.IsAbs(home) {
		t.Fatalf("home is not absolute: %s", home)
	}
	if home != filepath.Join(dir, "relative") {
		t.Fatalf("home=%q", home)
	}
}

func TestHomeUsesDefaultProfile(t *testing.T) {
	originalProfile := defaultHomeProfile
	defaultHomeProfile = "preview"
	t.Cleanup(func() { defaultHomeProfile = originalProfile })
	t.Setenv(EnvHome, "")

	home, err := Home()
	if err != nil {
		t.Fatalf("home: %v", err)
	}
	userHome, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("user home: %v", err)
	}
	if want := filepath.Join(userHome, ".tasq-preview"); home != want {
		t.Fatalf("home=%q, want %q", home, want)
	}
}

func TestDefaultHomeProfileRejectsInvalidValue(t *testing.T) {
	originalProfile := defaultHomeProfile
	defaultHomeProfile = "Preview"
	t.Cleanup(func() { defaultHomeProfile = originalProfile })

	if _, err := DefaultHomeProfile(); err == nil {
		t.Fatal("DefaultHomeProfile() error = nil")
	}
}

func TestTasqCommandUsesBuildProfile(t *testing.T) {
	userHome := t.TempDir()
	t.Setenv("HOME", userHome)
	t.Setenv(EnvHome, "")
	tests := []struct {
		name    string
		profile string
		home    string
		want    string
		wantErr bool
	}{
		{name: "production", profile: "", want: "tq", home: ".tasq"},
		{name: "development", profile: "dev", want: "tqdev", home: ".tasq-dev"},
		{name: "unsupported", profile: "preview", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			originalProfile := defaultHomeProfile
			defaultHomeProfile = tt.profile
			t.Cleanup(func() { defaultHomeProfile = originalProfile })

			got, err := TasqCommand()
			if tt.wantErr {
				if err == nil {
					t.Fatal("TasqCommand() error = nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("TasqCommand: %v", err)
			}
			if home, err := Home(); err != nil || home != filepath.Join(userHome, tt.home) {
				t.Fatalf("Home() = %q, %v, want %s under HOME", home, err, tt.home)
			}
			if got != tt.want {
				t.Fatalf("TasqCommand() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestValidateTasqCommandRequiresCommandOnPath(t *testing.T) {
	originalProfile := defaultHomeProfile
	defaultHomeProfile = "dev"
	t.Cleanup(func() { defaultHomeProfile = originalProfile })
	t.Setenv("PATH", t.TempDir())

	if _, err := ValidateTasqCommand(); err == nil || !strings.Contains(err.Error(), `"tqdev"`) {
		t.Fatalf("ValidateTasqCommand() error = %v", err)
	}
}

func TestEnsureHomeCreatesLayout(t *testing.T) {
	home := filepath.Join(t.TempDir(), ".tasq")
	t.Setenv(EnvHome, home)
	resolved, err := EnsureHome()
	if err != nil {
		t.Fatalf("ensure home: %v", err)
	}
	if resolved != home {
		t.Fatalf("resolved=%q, want %q", resolved, home)
	}
	for _, path := range []string{ConfigDir(home), SystemDir(home), DataDir(home), LogDir(home)} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("stat %s: %v", path, err)
		}
		if !info.IsDir() {
			t.Fatalf("%s is not dir", path)
		}
	}
	if _, err := os.Stat(filepath.Join(home, "WORKFLOW.md")); !os.IsNotExist(err) {
		t.Fatalf("unexpected workflow: %v", err)
	}
}

func TestEnsureHomePreservesExistingWorkflow(t *testing.T) {
	home := filepath.Join(t.TempDir(), ".tasq")
	t.Setenv(EnvHome, home)
	const existing = "custom workflow\n"
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatalf("mkdir home: %v", err)
	}
	if err := os.WriteFile(filepath.Join(home, "WORKFLOW.md"), []byte(existing), 0o644); err != nil {
		t.Fatalf("write workflow: %v", err)
	}
	if _, err := EnsureHome(); err != nil {
		t.Fatalf("ensure home: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(home, "WORKFLOW.md"))
	if err != nil {
		t.Fatalf("read workflow: %v", err)
	}
	if string(content) != existing {
		t.Fatalf("workflow content=%q, want %q", content, existing)
	}
}

func TestDefaultTaskPromptIncludesAgentTaskInstructions(t *testing.T) {
	template := DefaultTaskPrompt()
	for _, want := range []string{
		"# Task\n",
		"Issue ID: {{ issue.id }}\n",
		"Write agent plan files, pull request summary drafts, and other temporary\n",
		"temporary artifacts under `~/codex`, `$CODEX_HOME`, or other external home\n",
		"2. Before branch creation, run `git fetch origin`. Use the base specified by the issue or the target repository's branch rules. If neither specifies a base, use the target repository's default branch. Target the same base in the PR.\n",
		"8. Move the issue to `review` when the pull request is ready for human review.\n",
		"## Complete the issue\n",
		"1. Run a review and resolve every High or higher severity finding.\n",
		"2. Leave an issue comment that summarizes the review result, including whether any High or higher severity findings were found and how they were handled.\n",
		"3. Create a pull request.\n",
		"4. After steps 1 through 3 are complete, run `tq issue update {{ issue.id }} --status review`\n",
	} {
		if !strings.Contains(template, want) {
			t.Fatalf("default workflow template missing %q", want)
		}
	}
}

func TestLoadReturnsDefaultsWhenConfigMissing(t *testing.T) {
	t.Setenv(EnvHome, t.TempDir())
	t.Setenv("USER", "agent")
	config, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if config.Author != "agent" {
		t.Fatalf("author=%q", config.Author)
	}
	if config.MaxConcurrentAgents != 10 {
		t.Fatalf("max=%d", config.MaxConcurrentAgents)
	}
}

func TestLoadReadsConfigYAML(t *testing.T) {
	home := t.TempDir()
	t.Setenv(EnvHome, home)
	if err := os.MkdirAll(ConfigDir(home), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ConfigPath(home), []byte("author: jiro\nmax_concurrent_agents: 3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	config, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if config.Author != "jiro" || config.MaxConcurrentAgents != 3 {
		t.Fatalf("config=%+v", config)
	}
}

func TestConfigResolveAppliesOverrides(t *testing.T) {
	author := "override"
	max := 2
	config := Config{Author: "file", MaxConcurrentAgents: 3}.Resolve(Overrides{
		Author:              &author,
		MaxConcurrentAgents: &max,
	})
	if config.Author != "override" || config.MaxConcurrentAgents != 2 {
		t.Fatalf("config=%+v", config)
	}
}
