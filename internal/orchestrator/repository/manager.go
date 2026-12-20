// Package repository manages the orchestrator's bare repositories.
package repository

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/version-1/tasq/internal/managed"
)

type Manager struct {
	Root     string
	Settings SettingsReader
}

type Repository struct {
	Path          string
	DefaultBranch string
}

const trackingRefs = "+refs/heads/*:refs/remotes/origin/*"

var slugPattern = regexp.MustCompile("^(?:[A-Z][A-Z0-9_]{0,19}|[a-z][a-z0-9-]{0,63})$")
var errPath = errors.New("invalid managed repository path")

// Sync clones on first use and refreshes only origin tracking refs on retry.
// The caller owns the managed root.
func (m Manager) Sync(ctx context.Context, slug, remote string) (Repository, error) {
	unlock := lockProject(slug)
	defer unlock()
	return m.sync(ctx, slug, remote)
}

func (m Manager) sync(ctx context.Context, slug, remote string) (Repository, error) {
	if _, err := managed.Repository(remote); err != nil {
		return Repository{}, err
	}
	dir, err := m.projectDir(slug)
	if err != nil {
		return Repository{}, err
	}
	repo := filepath.Join(dir, "repo.git")
	info, err := os.Lstat(repo)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return clone(ctx, dir, repo, remote)
	case err != nil || !info.IsDir():
		return Repository{}, errPath
	}
	if err := checkLayout(repo); err != nil {
		return Repository{}, err
	}
	bare, err := git(ctx, repo, "rev-parse", "--is-bare-repository")
	if err != nil || bare != "true" {
		return Repository{}, errPath
	}
	origin, err := git(ctx, repo, "config", "--local", "--get-all", "remote.origin.url")
	if err != nil || origin != remote {
		return Repository{}, errors.New("managed repository origin mismatch")
	}
	return refresh(ctx, repo)
}

func (m Manager) projectDir(slug string) (string, error) {
	if !filepath.IsAbs(m.Root) || !slugPattern.MatchString(slug) {
		return "", errPath
	}
	if err := os.MkdirAll(m.Root, 0700); err != nil {
		return "", err
	}
	root, err := filepath.EvalSymlinks(m.Root)
	if err != nil {
		return "", errPath
	}
	dir := filepath.Join(root, slug)
	if err := os.Mkdir(dir, 0700); err != nil && !errors.Is(err, os.ErrExist) {
		return "", err
	}
	if info, err := os.Lstat(dir); err != nil || !info.IsDir() {
		return "", errPath
	}
	return dir, nil
}

func clone(ctx context.Context, dir, repo, remote string) (Repository, error) {
	tmp, err := os.MkdirTemp(dir, ".clone-")
	if err != nil {
		return Repository{}, err
	}
	defer os.RemoveAll(tmp)
	if _, err := git(ctx, dir, "clone", "--bare", "--origin", "origin", "--", remote, tmp); err != nil {
		return Repository{}, err
	}
	if _, err := git(ctx, tmp, "config", "remote.origin.fetch", trackingRefs); err != nil {
		return Repository{}, err
	}
	result, err := refresh(ctx, tmp)
	if err != nil {
		return Repository{}, err
	}
	if err := os.Rename(tmp, repo); err != nil {
		return Repository{}, err
	}
	result.Path = repo
	return result, nil
}

func refresh(ctx context.Context, repo string) (Repository, error) {
	if _, err := git(ctx, repo, "fetch", "--prune", "--no-recurse-submodules", "--refmap=", "origin", trackingRefs); err != nil {
		return Repository{}, err
	}
	if _, err := git(ctx, repo, "remote", "set-head", "origin", "--auto"); err != nil {
		return Repository{}, err
	}
	ref, err := git(ctx, repo, "symbolic-ref", "refs/remotes/origin/HEAD")
	branch, ok := strings.CutPrefix(ref, "refs/remotes/origin/")
	if err != nil || !ok || branch == "" {
		return Repository{}, errors.New("cannot resolve remote default branch")
	}
	return Repository{Path: repo, DefaultBranch: branch}, nil
}

// A managed bare clone never redirects Git to another common directory.
func checkLayout(repo string) error {
	if _, err := os.Lstat(filepath.Join(repo, "commondir")); !errors.Is(err, os.ErrNotExist) {
		return errPath
	}
	for _, name := range []string{"worktrees", "refs/heads", "objects", "objects/pack", "objects/info", "refs", "refs/remotes", "refs/remotes/origin", "logs", "logs/refs", "logs/refs/remotes", "logs/refs/remotes/origin", "config", "HEAD", "packed-refs", "FETCH_HEAD"} {
		info, err := os.Lstat(filepath.Join(repo, name))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil || info.Mode()&os.ModeSymlink != 0 {
			return errPath
		}
	}
	return nil
}
