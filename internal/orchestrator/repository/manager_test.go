package repository

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const remote = "git@example.test:team/app.git"

func run(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %v %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func setupRemote(t *testing.T) Manager {
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("PATH", home+":"+os.Getenv("PATH"))
	t.Setenv("UPSTREAM", filepath.Join(home, "upstream.git"))
	// Only SSH is simulated. Git negotiates with a real upload-pack.
	script := `#!/bin/sh
case "$*" in *-oBatchMode=yes*) ;; *) exit 2 ;; esac
test "$GIT_TERMINAL_PROMPT" = 0 || exit 3
if test "$DENY" = yes; then
 echo "Permission denied secret-token" >&2
 exit 1
fi
exec git upload-pack "$UPSTREAM"
`
	if err := os.WriteFile(filepath.Join(home, "ssh"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	run(t, home, "init", "-b", "trunk", "source")
	src := filepath.Join(home, "source")
	run(t, src, "-c", "user.name=test", "-c", "user.email=test@example.test", "commit", "--allow-empty", "-m", "initial")
	run(t, src, "branch", "old")
	run(t, home, "clone", "--bare", "source", "upstream.git")
	if err := os.RemoveAll(src); err != nil {
		t.Fatal(err)
	}
	return Manager{Root: filepath.Join(home, "projects")}
}

func TestSync(t *testing.T) {
	m := setupRemote(t)
	src := filepath.Join(os.Getenv("HOME"), "source")
	path := filepath.Join(m.Root, "app", "repo.git")
	sync := func(deny string) (Repository, error) {
		t.Setenv("DENY", deny)
		t.Setenv("GIT_DIR", src)
		defer os.Unsetenv("GIT_DIR")
		return m.Sync(t.Context(), "app", remote)
	}
	checkFailure := func() {
		t.Helper()
		if _, err := sync("yes"); err == nil || strings.Contains(err.Error(), "secret-token") {
			t.Fatalf("auth failure: %v", err)
		}
	}
	checkFailure()
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("published failed clone")
	}
	repo, err := sync("no")
	if err != nil || repo != (Repository{path, "trunk"}) {
		t.Fatalf("%+v %v", repo, err)
	}
	if run(t, path, "rev-parse", "--is-bare-repository") != "true" {
		t.Fatal("not bare")
	}
	run(t, path, "show-ref", "--verify", "refs/remotes/origin/old")
	run(t, path, "branch", "local-only", "HEAD")
	run(t, path, "config", "remote.origin.fetch", "+refs/heads/*:refs/heads/*")
	upstream := os.Getenv("UPSTREAM")
	run(t, upstream, "branch", "-m", "trunk", "release/v1")
	run(t, upstream, "branch", "-D", "old")
	checkFailure()
	repo, err = sync("no")
	if err != nil || repo.DefaultBranch != "release/v1" {
		t.Fatalf("%+v %v", repo, err)
	}
	run(t, path, "show-ref", "--verify", "refs/heads/local-only")
	if got := run(t, path, "for-each-ref", "--format=%(refname)", "refs/remotes/origin"); got != "refs/remotes/origin/HEAD\nrefs/remotes/origin/release/v1" {
		t.Fatal(got)
	}
	if _, err := m.Sync(t.Context(), "app", "git@example.test:other.git"); err == nil {
		t.Fatal("accepted another remote")
	}
}

func TestContainment(t *testing.T) {
	m := Manager{Root: t.TempDir()}
	for _, slug := range []string{"", "..", "../escape", "a/b", "/tmp"} {
		if _, err := m.Sync(t.Context(), slug, remote); !errors.Is(err, errPath) {
			t.Fatalf("%q: %v", slug, err)
		}
	}
	for _, name := range []string{"link", "app/repo.git"} {
		target := filepath.Join(m.Root, name)
		if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(t.TempDir(), target); err != nil {
			t.Fatal(err)
		}
		if _, err := m.Sync(t.Context(), strings.Split(name, "/")[0], remote); !errors.Is(err, errPath) {
			t.Fatalf("%q: %v", name, err)
		}
	}
}

func TestRedirectedGitDirectory(t *testing.T) {
	for _, name := range []string{"commondir", "objects", "refs", "refs/remotes/origin"} {
		repo := t.TempDir()
		target := filepath.Join(repo, name)
		if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(t.TempDir(), target); err != nil {
			t.Fatal(err)
		}
		if !errors.Is(checkLayout(repo), errPath) {
			t.Errorf("accepted %s", name)
		}
	}
}
