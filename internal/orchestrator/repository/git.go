package repository

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
)

// Keep host credential helpers and SSH agent access, but discard inherited
// Git checkout, tracing, transport and prompt overrides.
func git(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-c", "credential.interactive=false", "-c", "core.hooksPath=/dev/null"}, args...)...)
	cmd.Dir = dir
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "GIT_") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	cmd.Env = append(cmd.Env, "GIT_ALLOW_PROTOCOL=ssh:https", "GIT_TERMINAL_PROMPT=0", "GIT_ASKPASS=/usr/bin/false", "GCM_INTERACTIVE=never", "GIT_SSH_COMMAND=ssh -oBatchMode=yes -oStrictHostKeyChecking=yes")
	if args[0] != "clone" {
		cmd.Env = append(cmd.Env, "GIT_DIR=.")
	}
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil {
		return "", errors.New("git " + args[0] + " failed")
	}
	return strings.TrimSuffix(string(out), "\n"), nil
}
