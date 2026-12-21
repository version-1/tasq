package workspace

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// ManagedEnvironment prepares only the cache already granted by WritableRoots.
func (w Workspace) ManagedEnvironment() ([]string, error) {
	cache := w.ManagedCache()
	real, err := filepath.EvalSymlinks(cache)
	if err != nil {
		return nil, fmt.Errorf("resolve managed cache %s: %w", cache, err)
	}
	if real != cache || !filepath.IsAbs(cache) {
		return nil, fmt.Errorf("managed cache %s must be an absolute canonical path (resolved to %s)", cache, real)
	}
	// goenv otherwise replaces GOCACHE when its go shim runs.
	env := []string{"GOENV_DISABLE_GOCACHE=1"}
	for _, entry := range []struct{ key, dir string }{{"TMPDIR", "tmp"}, {"GOTMPDIR", "go-tmp"}, {"GOCACHE", "go-build"}} {
		path := filepath.Join(cache, entry.dir)
		if err := prepareCacheDir(path); err != nil {
			return nil, fmt.Errorf("prepare %s at %s: %w", entry.key, path, err)
		}
		env = append(env, entry.key+"="+path)
	}
	return env, nil
}

func prepareCacheDir(path string) error {
	if err := os.Mkdir(path, 0700); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New("expected a directory, not a file or symlink")
	}
	probe, err := os.CreateTemp(path, ".write-check-*")
	if err != nil {
		return err
	}
	if err := probe.Close(); err != nil {
		return err
	}
	return os.Remove(probe.Name())
}
