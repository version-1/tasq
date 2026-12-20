package workspace

import (
	"context"
	"errors"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"time"
)

// RunRemovalHook limits writes to the verified checkout. Never fall back to a
// host shell when the platform sandbox is missing or fails to start.
func RunRemovalHook(parent context.Context, script, path string, timeout time.Duration) error {
	if strings.TrimSpace(script) == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		const profile = `(version 1)
 (deny default)
 (allow process-exec process-fork file-read* sysctl-read mach-lookup)
 (allow file-write* (subpath (param "WORKTREE")) (literal "/dev/null"))`
		cmd = exec.CommandContext(ctx, "/usr/bin/sandbox-exec", "-D", "WORKTREE="+path, "-p", profile, "/bin/bash", "--noprofile", "--norc", "-c", script)
	case "linux":
		cmd = exec.CommandContext(ctx, "bwrap", "--die-with-parent", "--unshare-all", "--ro-bind", "/", "/", "--dev", "/dev", "--proc", "/proc", "--bind", path, path, "--chdir", path, "/bin/bash", "--noprofile", "--norc", "-c", script)
	default:
		return errors.New("managed hook sandbox unavailable")
	}
	cmd.Dir = path
	cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + path, "TMPDIR=" + path, "LANG=C"}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return ErrHookTimeout
	}
	return err
}
