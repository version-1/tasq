package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	tqconfig "github.com/version-1/tasq/internal/config"
	"github.com/version-1/tasq/internal/orchestrator/coordinator"
	"github.com/version-1/tasq/internal/orchestrator/httpserver"
	"github.com/version-1/tasq/internal/orchestrator/projectsync"
	"github.com/version-1/tasq/internal/orchestrator/repository"
	"github.com/version-1/tasq/internal/orchestrator/runner"
	"github.com/version-1/tasq/internal/orchestrator/runstore"
	"github.com/version-1/tasq/internal/orchestrator/tracker"
	"github.com/version-1/tasq/internal/orchestrator/workflow"
	"github.com/version-1/tasq/internal/orchestrator/workspace"
)

func main() {
	dbPath := flag.String("db", "", "SQLite database path")
	issueTrackerURL := flag.String("issue-tracker", "", "issue-tracker API base URL; enables polling when set")
	httpPort := flag.Int("port", -1, "orchestrator HTTP server port; overrides workflow server.port when >= 0")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	home, err := tqconfig.EnsureHome()
	if err != nil {
		log.Fatalf("ensure TQ_HOME: %v", err)
	}
	tasqCommand, err := tqconfig.ValidateTasqCommand()
	if err != nil {
		log.Fatalf("validate Tasq CLI command: %v", err)
	}
	resolvedDBPath := *dbPath
	if resolvedDBPath == "" {
		resolvedDBPath = tqconfig.OrchestratorDBPath(home)
	}
	store, err := runstore.Open(ctx, resolvedDBPath)
	if err != nil {
		log.Fatalf("open orchestrator store: %v", err)
	}
	defer func() {
		if err := store.Close(); err != nil {
			log.Printf("close orchestrator store: %v", err)
		}
	}()

	definition := workflow.Definition{Config: workflow.DefaultConfig(home), PromptTemplate: tqconfig.DefaultTaskPrompt()}
	definition.Config.CodexCommand = "codex --sandbox workspace-write app-server"
	definition.Config.WorkspaceRoot = ".worktrees/agents"
	resolvedIssueTrackerURL := *issueTrackerURL
	if resolvedIssueTrackerURL == "" {
		if apiURL, ok, err := tqconfig.IssueTrackerURLFromState(); err != nil {
			log.Fatalf("read issue-tracker state: %v", err)
		} else if ok {
			resolvedIssueTrackerURL = apiURL
		}
	}
	var refresher httpserver.Refresher
	var merger httpserver.AutoMerger
	var dispatcher *coordinator.Dispatcher
	if resolvedIssueTrackerURL != "" {
		trackerClient := tracker.NewClient(resolvedIssueTrackerURL)
		effectiveMaxConcurrentRuns, err := trackerClient.MaxConcurrentAgents(ctx)
		if err != nil {
			log.Fatalf("read DB concurrency: %v", err)
		}
		workflowResolver := workflow.NewResolver(trackerClient, definition)
		managed := repository.Worktrees{Store: store, Settings: trackerClient}
		dispatcher, err = coordinator.NewDispatcher(coordinator.DispatcherConfig{
			ProjectLockDir:    tqconfig.SystemDir(home),
			Managed:           managed,
			Tracker:           trackerClient,
			Store:             store,
			Runner:            runner.CodexRunner{},
			WorkflowResolver:  workflowResolver,
			TasqCommand:       tasqCommand,
			MaxConcurrentRuns: effectiveMaxConcurrentRuns,
		})
		if err != nil {
			log.Fatalf("create orchestrator dispatcher: %v", err)
		}
		poller, err := coordinator.NewPoller(coordinator.PollerConfig{
			ProjectLockDir: tqconfig.SystemDir(home),
			Reconcile:      coordinator.DeletionReconciler(trackerClient, store),
			Managed:        managed,
			Tracker:        trackerClient,
			Store:          store,
			Workspaces:     workspace.ProjectManager{},
			Workflow:       workflowResolver,
			Dispatcher:     dispatcher,
			Interval:       definition.Config.PollInterval,
			MaxActiveRuns:  effectiveMaxConcurrentRuns,
			OrchestratorID: "tasq-orchestrator",
		})
		if err != nil {
			log.Fatalf("create orchestrator poller: %v", err)
		}
		worker := projectsync.Worker{Tracker: trackerClient, Home: home, Store: store, StopProject: poller.StopProject}
		done := make(chan struct{})
		go func() {
			defer close(done)
			worker.Run(ctx, definition.Config.PollInterval)
		}()
		defer func() { <-done }()
		if err := poller.RecoverAutoMerges(ctx); err != nil {
			log.Fatalf("recover Auto Merge runs: %v", err)
		}
		merger = poller
		poller.Start(ctx)
		collector := repository.Collector{Worktrees: managed, Tracker: trackerClient, Refresh: make(chan struct{}, 1)}
		collected := make(chan struct{})
		go func() {
			defer close(collected)
			collector.Run(ctx)
		}()
		defer func() { <-collected }()
		refresher = refreshGroup{poller, collector}
		log.Printf("orchestrator polling issue-tracker=%s interval=%s max_concurrent=%d", resolvedIssueTrackerURL, definition.Config.PollInterval, effectiveMaxConcurrentRuns)
	} else {
		log.Printf("orchestrator polling disabled; set --issue-tracker or start issue-tracker with TQ_HOME state")
	}
	port := definition.Config.ServerPort
	if *httpPort >= 0 {
		port = *httpPort
	}
	orchestratorAddr := ""
	if port >= 0 {
		server := httpserver.New(store, refresher)
		server.AutoMerger = merger
		address, err := httpserver.ListenAndServe(ctx, port, server.Handler())
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("start orchestrator http server: %v", err)
		}
		orchestratorAddr = address
		log.Printf("orchestrator http server listening on %s", address)
	} else {
		log.Printf("orchestrator http server disabled; set --port to enable")
	}
	serviceState, err := tqconfig.NewCurrentServiceState(orchestratorAddr, resolvedDBPath)
	if err != nil {
		log.Fatalf("identify orchestrator process: %v", err)
	}
	if err := tqconfig.UpdateState(func(state *tqconfig.State) error {
		state.Orchestrator = &serviceState
		return nil
	}); err != nil {
		log.Fatalf("write orchestrator state: %v", err)
	}
	defer func() {
		if err := tqconfig.UpdateState(func(state *tqconfig.State) error {
			if state.Orchestrator != nil && state.Orchestrator.HasSameProcessIdentity(serviceState) {
				state.Orchestrator = nil
			}
			return nil
		}); err != nil {
			log.Printf("clear orchestrator state: %v", err)
		}
	}()
	<-ctx.Done()
	if dispatcher != nil {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := dispatcher.Shutdown(shutdownCtx); err != nil {
			log.Printf("shutdown orchestrator dispatcher: %v", err)
		}
	}
}

type refreshGroup []httpserver.Refresher

func (group refreshGroup) RequestRefresh() {
	for _, r := range group {
		r.RequestRefresh()
	}
}
