package tq

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tqconfig "github.com/version-1/tasq/internal/config"
)

func TestServiceStartLockHelper(t *testing.T) {
	if os.Getenv("TQ_SERVICE_START_LOCK_HELPER") != "1" {
		return
	}
	home, err := tqconfig.EnsureHome()
	if err != nil {
		t.Fatalf("ensure home: %v", err)
	}
	lock, err := acquireServiceStartLock(home)
	if err != nil {
		t.Fatalf("acquire service start lock: %v", err)
	}
	defer lock.Close()
	fmt.Fprintln(os.Stdout, "locked")
	_, _ = io.Copy(io.Discard, os.Stdin)
}

func TestServiceStartAddressesUsesFallbackWhenDefaultPortIsUnavailable(t *testing.T) {
	defaults := defaultServiceAddresses()
	listener, err := net.Listen("tcp", defaults.issueTracker)
	if err == nil {
		defer listener.Close()
	}

	addresses, fallback, err := serviceStartAddresses()
	if err != nil {
		t.Fatalf("service start addresses: %v", err)
	}
	if !fallback {
		t.Fatal("fallback = false, want true")
	}
	for _, address := range []string{addresses.issueTracker, addresses.orchestrator, addresses.web, addresses.agent} {
		if !strings.HasPrefix(address, "127.0.0.1:") {
			t.Fatalf("address = %q, want loopback address", address)
		}
	}
	if addresses.issueTracker == defaults.issueTracker || addresses.web == defaults.web {
		t.Fatalf("fallback addresses = %+v, want tracker and web ports replaced", addresses)
	}
}

func TestServiceStopGraceForOrchestratorAllowsDispatcherShutdown(t *testing.T) {
	if got, want := serviceStopGraceFor(serviceOrchestrator), 35*time.Second; got != want {
		t.Fatalf("orchestrator stop grace = %s, want %s", got, want)
	}
	if got, want := serviceStopGraceFor(serviceWeb), serviceStopGrace; got != want {
		t.Fatalf("web stop grace = %s, want %s", got, want)
	}
}

func TestStatusForServiceReportsCurrentProcessWithMatchingIdentityAsRunning(t *testing.T) {
	originalMatchesProcessIdentity := serviceMatchesProcessIdentity
	defer func() { serviceMatchesProcessIdentity = originalMatchesProcessIdentity }()
	serviceMatchesProcessIdentity = func(service *tqconfig.ServiceState) (bool, error) {
		return true, nil
	}

	status := statusForService(serviceOrchestrator, &tqconfig.ServiceState{
		PID:              os.Getpid(),
		Addr:             "127.0.0.1:37652",
		StartedAt:        time.Now().Add(-time.Minute),
		ProcessStartedAt: time.Date(2026, time.September, 6, 3, 4, 5, 0, time.UTC),
		Executable:       "/usr/local/bin/orchestrator",
	})
	if status.State != "running" {
		t.Fatalf("status state = %q, want running", status.State)
	}
}

func TestServiceCommandEnvSetsManagedExecutionContract(t *testing.T) {
	home := t.TempDir()
	environment := serviceCommandEnv(home, []string{
		"PATH=/usr/bin",
		"TQ_HOME=/other/home",
		"TQ_HOME_SUFFIX=preserved",
		"TQ_HOME=/another/home",
		"TQ_EXECUTABLE=/old/tq",
		"TQ_MANAGED_RUN=0",
	})

	var homes []string
	for _, entry := range environment {
		if strings.HasPrefix(entry, tqconfig.EnvHome+"=") {
			homes = append(homes, entry)
		}
	}
	if len(homes) != 1 || homes[0] != tqconfig.EnvHome+"="+home {
		t.Fatalf("TQ_HOME entries = %v, want exactly %s=%s", homes, tqconfig.EnvHome, home)
	}
	if !containsString(environment, "TQ_HOME_SUFFIX=preserved") {
		t.Fatalf("environment = %v, want TQ_HOME_SUFFIX preserved", environment)
	}
	for _, want := range []string{
		tqconfig.EnvManagedRun + "=1",
	} {
		if !containsString(environment, want) {
			t.Fatalf("environment = %v, want %q", environment, want)
		}
	}
	if containsEnvironmentEntry(environment, "TQ_EXECUTABLE") {
		t.Fatalf("environment retained legacy TQ_EXECUTABLE: %v", environment)
	}
}

func TestValidateServiceExecutablesReportsAllUnavailableTargets(t *testing.T) {
	home := t.TempDir()
	err := validateServiceExecutables(home)
	if err == nil {
		t.Fatal("validate service executables error = nil")
	}
	message := err.Error()
	for _, name := range []serviceName{serviceIssueTracker, serviceWeb, serviceAgent, serviceOrchestrator} {
		path := serviceExecutablePath(home, name)
		for _, want := range []string{string(name) + ": missing", path} {
			if !strings.Contains(message, want) {
				t.Errorf("error = %q, want %q", message, want)
			}
		}
	}
	if !strings.Contains(message, "resolved TQ_HOME "+home) || !strings.Contains(message, "curl -fsSLO https://raw.githubusercontent.com/version-1/tasq/main/scripts/install.sh") || !strings.Contains(message, "TQ_HOME="+home+" sh install.sh") {
		t.Fatalf("error = %q, want home and reinstall instructions", message)
	}
}

func TestValidateServiceExecutablesAllServices(t *testing.T) {
	home := t.TempDir()
	for _, name := range []serviceName{serviceIssueTracker, serviceWeb, serviceAgent, serviceOrchestrator} {
		path := serviceExecutablePath(home, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := validateServiceExecutables(home); err != nil {
		t.Fatalf("four-service executable validation: %v", err)
	}
}

func TestConfirmServicePortsRejectsOccupiedOrchestrator(t *testing.T) {
	occupied, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer occupied.Close()
	addresses := serviceAddresses{issueTracker: "127.0.0.1:0", web: "127.0.0.1:0", orchestrator: occupied.Addr().String()}
	if err := confirmServicePortsAvailable(addresses); err == nil {
		t.Fatal("expected port conflict")
	}
}

func TestCommandForServiceUsesHomeSystemBinExecutable(t *testing.T) {
	home := t.TempDir()
	path := serviceExecutablePath(home, serviceIssueTracker)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create service bin dir: %v", err)
	}
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatalf("write service executable: %v", err)
	}
	command, err := commandForService(context.Background(), home, managedService{name: serviceIssueTracker})
	if err != nil {
		t.Fatalf("command for service: %v", err)
	}
	if command.Path != path {
		t.Fatalf("command path = %q, want %q", command.Path, path)
	}
	if !containsString(command.Env, tqconfig.EnvHome+"="+home) {
		t.Fatalf("command environment does not contain resolved home: %v", command.Env)
	}
	if !containsString(command.Env, tqconfig.EnvManagedRun+"=1") {
		t.Fatalf("command environment does not contain managed execution contract: %v", command.Env)
	}
}

func TestServiceStartLeavesLegacyManagedCLIWhenServiceIsRunning(t *testing.T) {
	home := t.TempDir()
	t.Setenv(tqconfig.EnvHome, home)
	originalMatchesProcessIdentity := serviceMatchesProcessIdentity
	defer func() { serviceMatchesProcessIdentity = originalMatchesProcessIdentity }()
	serviceMatchesProcessIdentity = func(service *tqconfig.ServiceState) (bool, error) {
		return true, nil
	}
	if _, err := tqconfig.EnsureHome(); err != nil {
		t.Fatalf("ensure home: %v", err)
	}
	managedCLI := filepath.Join(serviceInstallDir(home), "tq-managed")
	if err := os.MkdirAll(filepath.Dir(managedCLI), 0o755); err != nil {
		t.Fatalf("create managed cli directory: %v", err)
	}
	if err := os.WriteFile(managedCLI, []byte("original cli"), 0o755); err != nil {
		t.Fatalf("write managed cli: %v", err)
	}
	if err := tqconfig.UpdateState(func(state *tqconfig.State) error {
		state.IssueTracker = &tqconfig.ServiceState{
			PID:              os.Getpid(),
			ProcessStartedAt: time.Date(2026, time.September, 6, 3, 4, 5, 0, time.UTC),
			Executable:       "/usr/local/bin/issue-tracker",
		}
		return nil
	}); err != nil {
		t.Fatalf("write running service state: %v", err)
	}

	err := (app{}).serviceStart(context.Background(), nil, config{})
	if err == nil || !strings.Contains(err.Error(), "already running") {
		t.Fatalf("service start error = %v", err)
	}
	content, err := os.ReadFile(managedCLI)
	if err != nil {
		t.Fatalf("read managed cli: %v", err)
	}
	if string(content) != "original cli" {
		t.Fatalf("managed cli was replaced: %q", content)
	}
}

func TestValidateServiceExecutableRejectsNonRegularOrNonExecutableFiles(t *testing.T) {
	home := t.TempDir()
	path := serviceExecutablePath(home, serviceWeb)
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatalf("create non-regular service path: %v", err)
	}
	if err := validateServiceExecutable(serviceWeb, path); err == nil || !strings.Contains(err.Error(), "not a regular file") {
		t.Fatalf("directory validation error = %v, want non-regular file", err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatalf("remove service directory: %v", err)
	}
	if err := os.WriteFile(path, []byte("service"), 0o644); err != nil {
		t.Fatalf("write non-executable service: %v", err)
	}
	if err := validateServiceExecutable(serviceWeb, path); err == nil || !strings.Contains(err.Error(), "not executable") {
		t.Fatalf("non-executable validation error = %v, want non-executable", err)
	}
}

func TestServiceInstallDirUsesResolvedHomeSystemBin(t *testing.T) {
	home := t.TempDir()
	if got, want := serviceInstallDir(home), filepath.Join(home, "system", "bin"); got != want {
		t.Fatalf("service install dir = %q, want %q", got, want)
	}
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func containsEnvironmentEntry(values []string, name string) bool {
	for _, value := range values {
		if strings.HasPrefix(value, name+"=") {
			return true
		}
	}
	return false
}

func TestConfirmServicePortsAvailableFailsWhenCandidateIsTaken(t *testing.T) {
	addresses, err := allocateServiceAddresses()
	if err != nil {
		t.Fatalf("allocate service addresses: %v", err)
	}
	listener, err := net.Listen("tcp", addresses.web)
	if err != nil {
		t.Fatalf("take candidate port: %v", err)
	}
	defer listener.Close()

	if err := confirmServicePortsAvailable(addresses); err == nil {
		t.Fatal("confirm service ports available succeeded after candidate was taken")
	}
}

func TestConfirmServicePortFallbackRejectsNonInteractiveInput(t *testing.T) {
	var output bytes.Buffer
	application := app{
		stdin:  strings.NewReader("yes\n"),
		stdout: &output,
	}

	confirmed, err := application.confirmServicePortFallback(serviceAddresses{
		issueTracker: "127.0.0.1:41001",
		orchestrator: "127.0.0.1:41002",
		web:          "127.0.0.1:41003",
	})
	if err == nil {
		t.Fatal("confirmation error = nil, want non-interactive input error")
	}
	if confirmed {
		t.Fatal("confirmed = true, want false")
	}
	if output.Len() != 0 {
		t.Fatalf("prompt output = %q, want empty", output.String())
	}
}

func TestServiceStartFailsWhenAnotherStartHoldsHomeLock(t *testing.T) {
	home := t.TempDir()
	t.Setenv(tqconfig.EnvHome, home)

	command := exec.Command(os.Args[0], "-test.run=^TestServiceStartLockHelper$")
	command.Env = append(os.Environ(), "TQ_SERVICE_START_LOCK_HELPER=1", tqconfig.EnvHome+"="+home)
	stdin, err := command.StdinPipe()
	if err != nil {
		t.Fatalf("create helper stdin: %v", err)
	}
	stdout, err := command.StdoutPipe()
	if err != nil {
		t.Fatalf("create helper stdout: %v", err)
	}
	if err := command.Start(); err != nil {
		t.Fatalf("start lock helper: %v", err)
	}
	t.Cleanup(func() {
		_ = stdin.Close()
		_ = command.Wait()
	})
	line, err := bufio.NewReader(stdout).ReadString('\n')
	if err != nil {
		t.Fatalf("wait for lock helper: %v", err)
	}
	if line != "locked\n" {
		t.Fatalf("lock helper output = %q, want locked", line)
	}

	var stdoutBuffer bytes.Buffer
	var stderrBuffer bytes.Buffer
	code := run(context.Background(), []string{"service", "start", "-y"}, strings.NewReader(""), &stdoutBuffer, &stderrBuffer)
	if code != 1 {
		t.Fatalf("code = %d, want 1; stderr=%s", code, stderrBuffer.String())
	}
	if got := decodeCLIError(t, stderrBuffer.String()); got != "service start is already in progress" {
		t.Fatalf("error = %q, want service start lock error", got)
	}
	if stdoutBuffer.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdoutBuffer.String())
	}
	for _, logName := range []string{"issue-tracker.log", "orchestrator.log", "web.log", "agent.log"} {
		if _, err := os.Stat(filepath.Join(tqconfig.LogDir(home), logName)); !os.IsNotExist(err) {
			t.Fatalf("service log exists while start lock held: %s, err=%v", logName, err)
		}
	}
}

func TestAgentPortAndLog(t *testing.T) {
	addresses, err := allocateServiceAddresses()
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", addresses.agent)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	if err := confirmServicePortsAvailable(addresses); err == nil || !strings.Contains(err.Error(), addresses.agent) {
		t.Fatalf("expected agent conflict, got %v", err)
	}
	home := t.TempDir()
	t.Setenv(tqconfig.EnvHome, home)
	log, err := openServiceLog(home, "agent.log")
	if err != nil {
		t.Fatal(err)
	}
	_, err = log.WriteString("first\nsecond\n")
	if err != nil {
		t.Fatal(err)
	}
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}
	out, stderr, code := runCLI(t, []string{"logs", "agent", "-n", "1"})
	if code != 0 || out != "second\n" {
		t.Fatalf("%d %s %s", code, out, stderr)
	}
}

func TestUpdateAddsAgentToExistingHome(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("TQ_TEST_EXECUTABLE", exe)
	installUpdateTestCLI(t, `exec "$TQ_TEST_EXECUTABLE" -test.run='^TestInstalledMigrationCLI$' -- "$@"`)
	home := t.TempDir()
	t.Setenv(tqconfig.EnvHome, home)
	for _, args := range [][]string{{"migrate"}, {"migrate", "orchestrator"}} {
		if _, stderr, code := runCLI(t, args); code != 0 {
			t.Fatal(stderr)
		}
	}
	if err := checkServiceMigration(t.Context(), "agent", tqconfig.AgentDBPath(home)); err == nil || !strings.Contains(err.Error(), "migrate agent") {
		t.Fatalf("expected migration guidance, got %v", err)
	}
	runner := defaultUpdateRunner{app: app{stdout: io.Discard}}
	for range 2 {
		if err := runner.migrate(t.Context()); err != nil {
			t.Fatal(err)
		}
		if err := checkServiceMigration(t.Context(), "agent", tqconfig.AgentDBPath(home)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestReleaseArchiveRequiresAgentBeforeInstalling(t *testing.T) {
	for _, includeAgent := range []bool{false, true} {
		dir := t.TempDir()
		t.Setenv("HOME", dir)
		home := filepath.Join(dir, ".tasq")
		t.Setenv(tqconfig.EnvHome, home)
		archive := filepath.Join(dir, "release.tar.gz")
		file, err := os.Create(archive)
		if err != nil {
			t.Fatal(err)
		}
		compressed := gzip.NewWriter(file)
		writer := tar.NewWriter(compressed)
		names := []string{"tq", "web", "issue-tracker", "orchestrator"}
		if includeAgent {
			names = append(names, "agent")
		}
		for _, name := range names {
			if err := writer.WriteHeader(&tar.Header{Name: name, Mode: 0755, Size: int64(len(name))}); err != nil {
				t.Fatal(err)
			}
			if _, err := io.WriteString(writer, name); err != nil {
				t.Fatal(err)
			}
		}
		for _, closer := range []io.Closer{writer, compressed, file} {
			if err := closer.Close(); err != nil {
				t.Fatal(err)
			}
		}
		extracted := filepath.Join(dir, "extracted")
		err = extractReleaseArchive(archive, extracted)
		if !includeAgent {
			if err == nil || !strings.Contains(err.Error(), "does not contain agent") {
				t.Fatalf("incomplete archive: %v", err)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if err := installExtractedExecutables(extracted); err != nil {
			t.Fatal(err)
		}
		if err := validateServiceExecutables(home); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(serviceExecutablePath(home, serviceAgent))
		if err != nil || string(data) != "agent" {
			t.Fatalf("installed agent: %q %v", data, err)
		}
	}
}
