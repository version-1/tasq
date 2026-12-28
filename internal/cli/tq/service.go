package tq

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	tqconfig "github.com/version-1/tasq/internal/config"
)

const (
	serviceHealthTimeout         = 10 * time.Second
	serviceStopGrace             = 5 * time.Second
	orchestratorServiceStopGrace = 35 * time.Second
)

type serviceName string

const (
	serviceIssueTracker serviceName = "issue-tracker"
	serviceOrchestrator serviceName = "orchestrator"
	serviceWeb          serviceName = "web"
	serviceAgent        serviceName = "agent"
)

var serviceMatchesProcessIdentity = func(service *tqconfig.ServiceState) (bool, error) {
	return service.MatchesProcessIdentity()
}

type serviceStatus struct {
	Name      string `json:"name"`
	State     string `json:"state"`
	PID       int    `json:"pid,omitempty"`
	Addr      string `json:"addr,omitempty"`
	Port      int    `json:"port,omitempty"`
	Uptime    string `json:"uptime,omitempty"`
	StartedAt string `json:"started_at,omitempty"`
}

type managedService struct {
	name    serviceName
	logName string
	args    []string
}

type serviceAddresses struct {
	issueTracker string
	orchestrator string
	web          string
	agent        string
}

type serviceStartLock struct {
	file *os.File
}

func (a app) routeService(ctx context.Context, args []string, cfg config) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-help" || args[0] == "--help" {
		printServiceHelp(a.stdout)
		return nil
	}
	action := args[0]
	if action == "stop" {
		if err := rejectManagedServiceMutation("stop"); err != nil {
			return err
		}
	}
	switch action {
	case "start":
		return a.serviceStart(ctx, args[1:], cfg)
	case "stop":
		return a.serviceStop(ctx, args[1:], cfg)
	case "status":
		return a.serviceStatus(ctx, args[1:], cfg)
	default:
		return usageError("unknown service action %q", action)
	}
}

func (a app) routeOrchestrator(ctx context.Context, args []string, cfg config) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-help" || args[0] == "--help" {
		printOrchestratorHelp(a.stdout)
		return nil
	}
	action := args[0]
	if action == "start" || action == "stop" {
		if err := rejectManagedServiceMutation("orchestrator " + action); err != nil {
			return err
		}
	}
	switch action {
	case "start":
		return a.orchestratorStart(ctx, args[1:], cfg)
	case "stop":
		return a.orchestratorStop(ctx, args[1:], cfg)
	case "status":
		return a.orchestratorStatus(ctx, args[1:], cfg)
	default:
		return usageError("unknown orchestrator action %q", action)
	}
}

func (a app) orchestratorStart(ctx context.Context, args []string, cfg config) error {
	if len(args) != 0 {
		return usageError("usage: tq orchestrator start")
	}
	home, err := tqconfig.EnsureHome()
	if err != nil {
		return err
	}
	lock, err := acquireServiceStartLock(home)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := cleanupStaleServices(); err != nil {
		return err
	}
	state, err := tqconfig.ReadState()
	if err != nil {
		return err
	}
	orchestratorRunning, err := serviceStateRunning(state.Orchestrator)
	if err != nil {
		return err
	}
	if orchestratorRunning {
		return usageError("orchestrator is already running")
	}
	if state.IssueTracker == nil || !processAlive(state.IssueTracker.PID) {
		return errors.New("issue-tracker is not running; run `tq service start` first")
	}
	if err := validateServiceExecutable(serviceOrchestrator, serviceExecutablePath(home, serviceOrchestrator)); err != nil {
		return err
	}
	if err := checkOrchestratorMigrationTargetNoPending(ctx, home); err != nil {
		return fmt.Errorf("migration pre-flight check failed: %w", err)
	}
	addr := defaultServiceAddresses().orchestrator
	if err := confirmServicePortAvailable(addr); err != nil {
		// Port zero lets the orchestrator bind a free loopback port and publish it in state.
		addr = "127.0.0.1:0"
	}
	issueTrackerURL, ok, err := tqconfig.IssueTrackerURLFromState()
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("issue-tracker is not running; run `tq service start` first")
	}
	if err := launchServices(ctx, home, []managedService{orchestratorCommand(home, issueTrackerURL, addr)}); err != nil {
		return err
	}
	if cfg.output == "json" {
		return a.orchestratorStatus(ctx, nil, cfg)
	}
	return writeSuccess(a.stdout, "Orchestrator started")
}

func (a app) orchestratorStop(ctx context.Context, args []string, cfg config) error {
	if len(args) != 0 {
		return usageError("usage: tq orchestrator stop")
	}
	if err := stopServiceByName(ctx, serviceOrchestrator); err != nil {
		return err
	}
	if err := cleanupServiceState(serviceOrchestrator, true); err != nil {
		return err
	}
	if cfg.output == "json" {
		return a.orchestratorStatus(ctx, nil, cfg)
	}
	return writeSuccess(a.stdout, "Orchestrator stopped")
}

func (a app) orchestratorStatus(ctx context.Context, args []string, cfg config) error {
	if len(args) != 0 {
		return usageError("usage: tq orchestrator status")
	}
	if err := cleanupStaleServices(); err != nil {
		return err
	}
	state, err := tqconfig.ReadState()
	if err != nil {
		return err
	}
	status := statusForService(serviceOrchestrator, state.Orchestrator)
	if cfg.output == "json" {
		return writeJSON(a.stdout, status)
	}
	return writeServiceStatuses(a.stdout, []serviceStatus{status})
}

func (a app) serviceStart(ctx context.Context, args []string, cfg config) error {
	fs := newFlagSet("service start")
	yes := fs.Bool("y", false, "start without confirmation")
	if err := fs.Parse(args); err != nil {
		return usageError("%s", err)
	}
	if fs.NArg() != 0 {
		return usageError("usage: tq service start [-y]")
	}
	home, err := tqconfig.EnsureHome()
	if err != nil {
		return err
	}
	lock, err := acquireServiceStartLock(home)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := cleanupStaleServices(); err != nil {
		return err
	}
	state, err := tqconfig.ReadState()
	if err != nil {
		return err
	}
	if state.IssueTracker != nil && processAlive(state.IssueTracker.PID) {
		return usageError("issue-tracker is already running")
	}
	if state.Web != nil && processAlive(state.Web.PID) {
		return usageError("web is already running")
	}
	if state.Agent != nil || state.Orchestrator != nil {
		return usageError("agent or orchestrator is already running")
	}
	if err := validateServiceExecutables(home); err != nil {
		return err
	}
	if err := checkMigrationTargetsNoPending(ctx); err != nil {
		return fmt.Errorf("migration pre-flight check failed: %w", err)
	}

	if err := checkOrchestratorMigrationTargetNoPending(ctx, home); err != nil {
		return err
	}
	if err := checkServiceMigration(ctx, "agent", tqconfig.AgentDBPath(home)); err != nil {
		return err
	}
	addresses, fallback, err := serviceStartAddresses()
	if err != nil {
		return err
	}
	if fallback {
		if !*yes {
			confirmed, err := a.confirmServicePortFallback(addresses)
			if err != nil {
				return err
			}
			if !confirmed {
				return errors.New("service start cancelled")
			}
		}
		if err := confirmServicePortsAvailable(addresses); err != nil {
			return err
		}
	}
	if err := startAllServices(ctx, home, addresses); err != nil {
		return err
	}
	if cfg.output == "json" {
		return a.serviceStatus(ctx, nil, cfg)
	}
	return writeServicesStarted(a.stdout)
}

func orchestratorCommand(home, tracker, addr string) managedService {
	_, port, _ := net.SplitHostPort(addr)
	return managedService{serviceOrchestrator, "orchestrator.log", []string{"-db", tqconfig.OrchestratorDBPath(home), "-issue-tracker", tracker, "-port", port}}
}

func startAllServices(ctx context.Context, home string, addr serviceAddresses) error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	tracker := "http://" + addr.issueTracker
	services := []managedService{
		{serviceIssueTracker, "issue-tracker.log", []string{"-addr", addr.issueTracker, "-db", tqconfig.IssueTrackerDBPath(home)}},
		{serviceWeb, "web.log", []string{"-addr", addr.web, "-tracker-url", tracker, "-agent-url", "http://" + addr.agent}},
		{serviceAgent, "agent.log", []string{"-addr", addr.agent, "-web-url", "http://" + addr.web, "-tracker-url", tracker, "-bin-dir", filepath.Dir(executable)}},
		orchestratorCommand(home, tracker, addr.orchestrator),
	}
	return launchServices(ctx, home, services)
}

// Roll back only children started by this invocation, even before they publish state.
func launchServices(ctx context.Context, home string, services []managedService) (err error) {
	var started []*os.Process
	defer func() {
		if err == nil {
			return
		}
		for i := len(started) - 1; i >= 0; i-- {
			err = errors.Join(err, terminateProcess(context.Background(), started[i], serviceStopGraceFor(services[i].name)))
		}
		err = errors.Join(err, cleanupStaleServices())
	}()
	for _, service := range services {
		child, startErr := startManagedService(ctx, home, service)
		if startErr != nil {
			return startErr
		}
		started = append(started, child)
		if err := waitServiceRunning(ctx, service.name, child.Pid); err != nil {
			return fmt.Errorf("%s startup failed: %w", service.name, err)
		}
	}
	return nil
}

func acquireServiceStartLock(home string) (*serviceStartLock, error) {
	path := filepath.Join(tqconfig.SystemDir(home), "service-start.lock")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open service start lock: %w", err)
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = file.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
			return nil, errors.New("service start is already in progress")
		}
		return nil, fmt.Errorf("lock service start: %w", err)
	}
	return &serviceStartLock{file: file}, nil
}

func (lock *serviceStartLock) Close() error {
	if lock == nil || lock.file == nil {
		return nil
	}
	unlockErr := syscall.Flock(int(lock.file.Fd()), syscall.LOCK_UN)
	closeErr := lock.file.Close()
	if unlockErr != nil {
		return fmt.Errorf("unlock service start: %w", unlockErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close service start lock: %w", closeErr)
	}
	return nil
}

func defaultServiceAddresses() serviceAddresses {
	return serviceAddresses{
		issueTracker: "127.0.0.1:" + strconv.Itoa(tqconfig.DefaultIssueTrackerPort),
		orchestrator: "127.0.0.1:" + strconv.Itoa(tqconfig.DefaultOrchestratorPort),
		web:          "127.0.0.1:" + strconv.Itoa(tqconfig.DefaultWebPort),
		agent:        "127.0.0.1:" + strconv.Itoa(tqconfig.DefaultAgentPort),
	}
}

func serviceStartAddresses() (serviceAddresses, bool, error) {
	addresses := defaultServiceAddresses()
	if err := confirmServicePortsAvailable(addresses); err == nil {
		return addresses, false, nil
	}

	fallback, err := allocateServiceAddresses()
	if err != nil {
		return serviceAddresses{}, false, fmt.Errorf("allocate fallback service ports: %w", err)
	}
	return fallback, true, nil
}

func allocateServiceAddresses() (serviceAddresses, error) {
	listeners := make([]net.Listener, 0, 4)
	for range 4 {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			for _, openListener := range listeners {
				_ = openListener.Close()
			}
			return serviceAddresses{}, err
		}
		listeners = append(listeners, listener)
	}
	addresses := serviceAddresses{
		issueTracker: listeners[0].Addr().String(),
		orchestrator: listeners[1].Addr().String(),
		agent:        listeners[3].Addr().String(),
		web:          listeners[2].Addr().String(),
	}
	for _, listener := range listeners {
		if err := listener.Close(); err != nil {
			return serviceAddresses{}, err
		}
	}
	return addresses, nil
}

func confirmServicePortsAvailable(addresses serviceAddresses) error {
	listeners := make([]net.Listener, 0, 4)
	serviceAddresses := []string{addresses.issueTracker, addresses.web, addresses.orchestrator, addresses.agent}
	for _, address := range serviceAddresses {
		listener, err := net.Listen("tcp", address)
		if err != nil {
			for _, openListener := range listeners {
				_ = openListener.Close()
			}
			return fmt.Errorf("service port %s is unavailable: %w", address, err)
		}
		listeners = append(listeners, listener)
	}
	for index, listener := range listeners {
		if err := listener.Close(); err != nil {
			return fmt.Errorf("release service port %d: %w", index, err)
		}
	}
	return nil
}

func confirmServicePortAvailable(address string) error {
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("service port %s is unavailable: %w", address, err)
	}
	if err := listener.Close(); err != nil {
		return fmt.Errorf("release service port %s: %w", address, err)
	}
	return nil
}

func (a app) confirmServicePortFallback(addresses serviceAddresses) (bool, error) {
	if !interactiveInput(a.stdin) {
		return false, errors.New("service port fallback requires interactive confirmation; rerun with -y to continue")
	}
	fmt.Fprintln(a.stdout, "Default service ports are in use. The following loopback ports will be used:")
	fmt.Fprintf(a.stdout, "  issue-tracker: %s\n", addresses.issueTracker)
	fmt.Fprintf(a.stdout, "  orchestrator:  %s\n", addresses.orchestrator)
	fmt.Fprintf(a.stdout, "  web:           %s\n", addresses.web)
	fmt.Fprintf(a.stdout, "  agent:         %s\n", addresses.agent)
	fmt.Fprint(a.stdout, "Start services with these ports? [y/N] ")
	line, err := bufio.NewReader(a.stdin).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return false, fmt.Errorf("read confirmation: %w", err)
	}
	answer := strings.ToLower(strings.TrimSpace(line))
	return answer == "y" || answer == "yes", nil
}

func interactiveInput(input io.Reader) bool {
	file, ok := input.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func (a app) serviceStop(ctx context.Context, args []string, cfg config) error {
	if len(args) != 0 {
		return usageError("service stop does not accept positional arguments")
	}
	for _, name := range []serviceName{serviceWeb, serviceAgent, serviceOrchestrator, serviceIssueTracker} {
		if err := stopServiceByName(ctx, name); err != nil {
			return err
		}
		if err := cleanupServiceState(name, true); err != nil {
			return err
		}
	}
	if cfg.output == "json" {
		return a.serviceStatus(ctx, nil, cfg)
	}
	return writeServicesStopped(a.stdout)
}

func (a app) serviceStatus(ctx context.Context, args []string, cfg config) error {
	if len(args) != 0 {
		return usageError("service status does not accept positional arguments")
	}
	if err := cleanupStaleServices(); err != nil {
		return err
	}
	state, err := tqconfig.ReadState()
	if err != nil {
		return err
	}
	statuses := []serviceStatus{
		statusForService(serviceIssueTracker, state.IssueTracker),
		statusForService(serviceOrchestrator, state.Orchestrator),
		statusForService(serviceWeb, state.Web),
		statusForService(serviceAgent, state.Agent),
	}
	if cfg.output == "json" {
		return writeJSON(a.stdout, statuses)
	}
	return writeServiceStatuses(a.stdout, statuses)
}

func startManagedService(ctx context.Context, home string, service managedService) (*os.Process, error) {
	cmd, err := commandForService(ctx, home, service)
	if err != nil {
		return nil, err
	}
	logFile, err := openServiceLog(home, service.logName)
	if err != nil {
		return nil, err
	}
	defer logFile.Close()
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start %s: %w", service.name, err)
	}
	go func() { _ = cmd.Wait() }()
	return cmd.Process, nil
}

func commandForService(ctx context.Context, home string, service managedService) (*exec.Cmd, error) {
	executable := serviceExecutablePath(home, service.name)
	if err := validateServiceExecutable(service.name, executable); err != nil {
		return nil, err
	}
	command := exec.CommandContext(ctx, executable, service.args...)
	command.Env = serviceCommandEnv(home, os.Environ())
	return command, nil
}

func validateServiceExecutables(home string) error {
	problems := make([]string, 0, 4)
	names := []serviceName{serviceIssueTracker, serviceWeb, serviceAgent, serviceOrchestrator}
	for _, name := range names {
		path := serviceExecutablePath(home, name)
		if err := validateServiceExecutable(name, path); err != nil {
			problems = append(problems, err.Error())
		}
	}
	if len(problems) == 0 {
		return nil
	}
	return fmt.Errorf("required service binaries are unavailable for resolved TQ_HOME %s:\n  %s\nReinstall Tasq with:\n  curl -fsSLO https://raw.githubusercontent.com/version-1/tasq/main/scripts/install.sh\n  TQ_HOME=%s sh install.sh", home, strings.Join(problems, "\n  "), home)
}

func validateServiceExecutable(name serviceName, path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%s: missing (expected %s)", name, path)
	}
	if err != nil {
		return fmt.Errorf("%s: inspect expected %s: %w", name, path, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s: not a regular file (expected %s)", name, path)
	}
	if info.Mode().Perm()&0o111 == 0 {
		return fmt.Errorf("%s: not executable (expected %s)", name, path)
	}
	return nil
}

func serviceExecutablePath(home string, name serviceName) string {
	return filepath.Join(tqconfig.SystemDir(home), "bin", string(name))
}

func serviceCommandEnv(home string, environment []string) []string {
	filtered := make([]string, 0, len(environment)+2)
	for _, entry := range environment {
		if !environmentEntryMatches(entry, tqconfig.EnvHome) &&
			!environmentEntryMatches(entry, "TQ_EXECUTABLE") &&
			!environmentEntryMatches(entry, tqconfig.EnvManagedRun) {
			filtered = append(filtered, entry)
		}
	}
	return append(filtered,
		tqconfig.EnvHome+"="+home,
		tqconfig.EnvManagedRun+"=1",
	)
}

func environmentEntryMatches(entry string, name string) bool {
	return strings.HasPrefix(entry, name+"=")
}

func rejectManagedServiceMutation(action string) error {
	if os.Getenv(tqconfig.EnvManagedRun) != "1" {
		return nil
	}
	return fmt.Errorf("tq service %s is unavailable inside an orchestrator-managed run; run it from a user shell", action)
}

func openServiceLog(home string, name string) (*os.File, error) {
	dir := tqconfig.LogDir(home)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create log dir: %w", err)
	}
	path := filepath.Join(dir, name)
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	return file, nil
}

func waitIssueTrackerHealthy(ctx context.Context, baseURL string) error {
	return waitHTTPHealthy(ctx, strings.TrimRight(baseURL, "/")+"/api/v1/health")
}

func waitWebHealthy(ctx context.Context, baseURL string) error {
	return waitHTTPHealthy(ctx, strings.TrimRight(baseURL, "/")+"/health")
}

func waitHTTPHealthy(ctx context.Context, url string) error {
	deadline := time.Now().Add(serviceHealthTimeout)
	client := http.Client{Timeout: time.Second}
	var lastErr error
	for time.Now().Before(deadline) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		response, err := client.Do(req)
		if err == nil {
			_ = response.Body.Close()
			if response.StatusCode >= 200 && response.StatusCode < 300 {
				return nil
			}
			lastErr = fmt.Errorf("unexpected status %d", response.StatusCode)
		} else {
			lastErr = err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
	if lastErr == nil {
		lastErr = errors.New("timeout")
	}
	return lastErr
}

func waitServiceRunning(ctx context.Context, name serviceName, pid int) error {
	deadline := time.Now().Add(serviceHealthTimeout)
	for time.Now().Before(deadline) {
		state, err := tqconfig.ReadState()
		if err != nil {
			return err
		}
		if service := serviceStateByName(state, name); service != nil && service.PID == pid && processAlive(pid) {
			switch name {
			case serviceIssueTracker:
				return waitIssueTrackerHealthy(ctx, "http://"+service.Addr)
			case serviceWeb:
				return waitWebHealthy(ctx, "http://"+service.Addr)
			}
			return nil
		}
		if !processAlive(pid) {
			return fmt.Errorf("process exited, see %s.log", name)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
	return errors.New("timeout waiting for service state")
}

func stopServiceByName(ctx context.Context, name serviceName) error {
	state, err := tqconfig.ReadState()
	if err != nil {
		return err
	}
	service := serviceStateByName(state, name)
	if service == nil || service.ProcessStartedAt.IsZero() {
		return nil
	}
	running, err := serviceStateRunning(service)
	if err != nil {
		return err
	}
	if !running {
		return nil
	}
	return terminatePID(ctx, service.PID, serviceStopGraceFor(name))
}

func serviceStopGraceFor(name serviceName) time.Duration {
	if name == serviceOrchestrator || name == serviceAgent {
		return orchestratorServiceStopGrace
	}
	return serviceStopGrace
}

func terminatePID(ctx context.Context, pid int, grace time.Duration) error {
	process, err := os.FindProcess(pid)
	if err != nil {
		return nil
	}
	return terminateProcess(ctx, process, grace)
}

func terminateProcess(ctx context.Context, process *os.Process, grace time.Duration) error {
	pid := process.Pid
	if err := process.Signal(syscall.SIGTERM); err != nil {
		if isProcessDone(err) {
			return nil
		}
		return err
	}
	deadline := time.Now().Add(grace)
	for time.Now().Before(deadline) {
		if !processAlive(pid) {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
	if err := process.Kill(); err != nil && !isProcessDone(err) {
		return err
	}
	return nil
}

func cleanupStaleServices() error {
	return tqconfig.UpdateState(func(state *tqconfig.State) error {
		issueTrackerRunning, err := serviceStateRunning(state.IssueTracker)
		if err != nil {
			return err
		}
		if !issueTrackerRunning {
			state.IssueTracker = nil
		}
		orchestratorRunning, err := serviceStateRunning(state.Orchestrator)
		if err != nil {
			return err
		}
		if !orchestratorRunning {
			state.Orchestrator = nil
		}
		agentRunning, err := serviceStateRunning(state.Agent)
		if err != nil {
			return err
		}
		if !agentRunning {
			state.Agent = nil
		}
		webRunning, err := serviceStateRunning(state.Web)
		if err != nil {
			return err
		}
		if !webRunning {
			state.Web = nil
		}
		return nil
	})
}

func serviceStateRunning(service *tqconfig.ServiceState) (bool, error) {
	if service == nil || !processAlive(service.PID) {
		return false, nil
	}
	if service.ProcessStartedAt.IsZero() {
		return true, nil
	}
	return serviceMatchesProcessIdentity(service)
}

func cleanupServiceState(name serviceName, force bool) error {
	return tqconfig.UpdateState(func(state *tqconfig.State) error {
		switch name {
		case serviceIssueTracker:
			if shouldClearServiceState(state.IssueTracker, force) {
				state.IssueTracker = nil
			}
		case serviceOrchestrator:
			if shouldClearServiceState(state.Orchestrator, force) {
				state.Orchestrator = nil
			}
		case serviceAgent:
			if shouldClearServiceState(state.Agent, force) {
				state.Agent = nil
			}
		case serviceWeb:
			if shouldClearServiceState(state.Web, force) {
				state.Web = nil
			}
		}
		return nil
	})
}

func shouldClearServiceState(service *tqconfig.ServiceState, force bool) bool {
	if service == nil || !processAlive(service.PID) {
		return true
	}
	if !force || service.ProcessStartedAt.IsZero() {
		return false
	}
	running, err := serviceStateRunning(service)
	return err != nil || !running
}

func serviceStateByName(state tqconfig.State, name serviceName) *tqconfig.ServiceState {
	switch name {
	case serviceIssueTracker:
		return state.IssueTracker
	case serviceOrchestrator:
		return state.Orchestrator
	case serviceAgent:
		return state.Agent
	case serviceWeb:
		return state.Web
	default:
		return nil
	}
}

func statusForService(name serviceName, service *tqconfig.ServiceState) serviceStatus {
	status := serviceStatus{Name: string(name), State: "stopped"}
	running, err := serviceStateRunning(service)
	if err != nil || !running {
		return status
	}
	status.State = "running"
	status.PID = service.PID
	status.Addr = service.Addr
	status.Port = servicePort(service.Addr)
	status.StartedAt = service.StartedAt.Format(time.RFC3339)
	status.Uptime = time.Since(service.StartedAt).Round(time.Second).String()
	return status
}

func servicePort(addr string) int {
	addr = strings.TrimRight(strings.TrimSpace(addr), "/")
	if strings.HasPrefix(addr, "http://") || strings.HasPrefix(addr, "https://") {
		if parsed, err := http.NewRequest(http.MethodGet, addr, nil); err == nil && parsed.URL.Port() != "" {
			port, _ := strconv.Atoi(parsed.URL.Port())
			return port
		}
	}
	if index := strings.LastIndex(addr, ":"); index >= 0 {
		port, _ := strconv.Atoi(addr[index+1:])
		return port
	}
	return 0
}

func processAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	return process.Signal(syscall.Signal(0)) == nil
}

func isProcessDone(err error) bool {
	return errors.Is(err, os.ErrProcessDone)
}

func printServiceHelp(w io.Writer) {
	fmt.Fprintln(w, "Usage: tq service <action>")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Actions:")
	fmt.Fprintln(w, "  start    Start issue-tracker, orchestrator, agent and web (-y skips fallback port confirmation)")
	fmt.Fprintln(w, "  stop     Stop web, agent, orchestrator, and issue-tracker")
	fmt.Fprintln(w, "  status   Show service status")
}

func printOrchestratorHelp(w io.Writer) {
	fmt.Fprintln(w, "Usage: tq orchestrator <action>")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Actions:")
	fmt.Fprintln(w, "  start    Start the local orchestrator using the running issue-tracker")
	fmt.Fprintln(w, "  stop     Stop the local orchestrator")
	fmt.Fprintln(w, "  status   Show local orchestrator status")
}
