package workspace

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"time"
)

// RunRemovalHook limits writes to the verified checkout. Never fall back to a
// host shell when the platform sandbox is missing or fails to start.
func RunRemovalHook(parent context.Context, script, path string, timeout time.Duration) error {
	return RunManagedHook(parent, script, path, timeout, nil)
}

func RunManagedHook(parent context.Context, script, path string, timeout time.Duration, roots []string) error {
	if strings.TrimSpace(script) == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		profile := `(version 1)
 (deny default)
 (allow process-exec process-fork file-read* sysctl-read mach-lookup)
 (allow file-write* (subpath (param "WORKTREE")) (literal "/dev/null"))`
		args := []string{"-D", "WORKTREE=" + path}
		for i, root := range roots {
			key := fmt.Sprintf("ROOT%d", i)
			args = append(args, "-D", key+"="+root)
			profile += fmt.Sprintf("\n(allow file-write* (subpath (param %q)))", key)
		}
		cmd = exec.CommandContext(ctx, "/usr/bin/sandbox-exec", append(args, "-p", profile, "/bin/bash", "--noprofile", "--norc", "-c", script)...)
	case "linux":
		args := []string{"--die-with-parent", "--unshare-all", "--ro-bind", "/", "/", "--dev", "/dev", "--proc", "/proc", "--bind", path, path}
		for _, root := range roots {
			args = append(args, "--bind", root, root)
		}
		cmd = exec.CommandContext(ctx, "bwrap", append(args, "--chdir", path, "/bin/bash", "--noprofile", "--norc", "-c", script)...)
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
