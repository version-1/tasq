package tq

import (
	"os"
	"testing"

	tqconfig "github.com/version-1/tasq/internal/config"
)

func useTempTQHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv(tqconfig.EnvHome, home)
	return home
}

func useUserShell(t *testing.T) {
	t.Helper()
	// Setenv registers restoration (including an originally empty value)
	// and rejects parallel tests. A user shell has no managed marker.
	t.Setenv(tqconfig.EnvManagedRun, "")
	if err := os.Unsetenv(tqconfig.EnvManagedRun); err != nil {
		t.Fatal(err)
	}
	useTempTQHome(t)
}

func useManagedRun(t *testing.T) {
	t.Helper()
	t.Setenv(tqconfig.EnvManagedRun, "1")
	useTempTQHome(t)
}
