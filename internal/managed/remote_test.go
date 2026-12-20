package managed

import "testing"

func TestRepository(t *testing.T) {
	for _, remote := range []string{"git@host:org/app.git", "https://host/org/app", "ssh://user@host:22/org/app.git"} {
		if got, err := Repository(remote); err != nil || got != "app" {
			t.Errorf("%s: %s %v", remote, got, err)
		}
	}
	for _, remote := range []string{"file:///tmp/repo", "ext::command", "https://token@host/app", "ssh://git:secret@host/app", "https://host/app?token=value", "-oProxyCommand=x:app", "/path", "file:repo", "ssh://-host/app"} {
		if _, err := Repository(remote); err == nil {
			t.Errorf("accepted %s", remote)
		}
	}
}
