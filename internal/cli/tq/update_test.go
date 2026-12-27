package tq

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tqconfig "github.com/version-1/tasq/internal/config"
)

func installUpdateTestCLI(t *testing.T, script string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "tq"), []byte("#!/bin/sh\nset -eu\n"+script+"\n"), 0755); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateRunsInstalledCLI(t *testing.T) {
	t.Setenv(tqconfig.EnvHome, t.TempDir())
	installUpdateTestCLI(t, `echo "$TQ_HOME $*"
if [ "$*" = "service start" ]; then
  read -r response
  echo "$response" >&2
fi`)
	var out, stderr bytes.Buffer
	r := defaultUpdateRunner{app: app{stdin: strings.NewReader("yes\n"), stdout: &out, stderr: &stderr}}
	if err := r.migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	for _, yes := range []bool{false, true} {
		if err := r.startServices(t.Context(), yes); err != nil {
			t.Fatal(err)
		}
	}
	var want strings.Builder
	for _, args := range []string{"migrate", "migrate orchestrator", "service start", "service start -y"} {
		want.WriteString(os.Getenv(tqconfig.EnvHome) + " " + args + "\n")
	}
	if out.String() != want.String() || stderr.String() != "yes\n" {
		t.Fatalf("stdout=%q stderr=%q", out.String(), stderr.String())
	}
}

func TestInstalledMigrationStopsOnFailure(t *testing.T) {
	t.Setenv(tqconfig.EnvHome, t.TempDir())
	installUpdateTestCLI(t, `echo "$*"
exit 1`)
	var out bytes.Buffer
	r := defaultUpdateRunner{app: app{stdout: &out}}
	err := r.migrate(t.Context())
	if err == nil || !strings.Contains(err.Error(), "migrate") || out.String() != "migrate\n" {
		t.Fatalf("err=%v calls=%q", err, out.String())
	}
}

func TestInstalledOrchestratorMigrationFailure(t *testing.T) {
	t.Setenv(tqconfig.EnvHome, t.TempDir())
	installUpdateTestCLI(t, `echo "$*"
if [ "$*" = "migrate orchestrator" ]; then exit 1; fi`)
	var out bytes.Buffer
	r := defaultUpdateRunner{app: app{stdout: &out}}
	err := r.migrate(t.Context())
	if err == nil || !strings.Contains(err.Error(), "migrate orchestrator") || out.String() != "migrate\nmigrate orchestrator\n" {
		t.Fatalf("err=%v calls=%q", err, out.String())
	}
}

func TestUpdateDoesNotStartServicesAfterMigrationFailure(t *testing.T) {
	r := &fakeUpdateRunner{target: "v0.9.0", migrateErr: errors.New("migration failed")}
	_, stderr, code := runCLIWithUpdateRunner(t, []string{"update", "-y"}, "", r)
	if code != 1 || !strings.Contains(stderr, "migration failed") {
		t.Fatalf("code=%d stderr=%s", code, stderr)
	}
	assertStringSlice(t, r.calls, []string{"current", "target:", "stop", "install:v0.9.0", "installed", "migrate"})
}
