package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/version-1/tasq/internal/agent/api"
	"github.com/version-1/tasq/internal/agent/codex"
	"github.com/version-1/tasq/internal/agent/runtime"
	"github.com/version-1/tasq/internal/agent/scheduler"
	"github.com/version-1/tasq/internal/agent/store"
	"github.com/version-1/tasq/internal/agent/tools"
	"github.com/version-1/tasq/internal/config"
	"github.com/version-1/tasq/internal/uiswitch"
)

func modelFlags(flags *flag.FlagSet, cfg *config.Agent) {
	flags.StringVar(&cfg.Model, "model", "", "override the Codex model")
	flags.StringVar(&cfg.ReasoningEffort, "reasoning-effort", "", "override the Codex reasoning effort")
}

func main() {
	executable, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	var cfg config.Agent
	flag.StringVar(&cfg.Addr, "addr", fmt.Sprintf("127.0.0.1:%d", config.DefaultAgentPort), "loopback listen address")
	flag.StringVar(&cfg.TrackerURL, "tracker-url", fmt.Sprintf("http://127.0.0.1:%d", config.DefaultIssueTrackerPort), "Issue Tracker origin")
	flag.StringVar(&cfg.WebURL, "web-url", "", "Issue Tracker web origin")
	flag.StringVar(&cfg.BinDir, "bin-dir", filepath.Dir(executable), "absolute Tasq CLI directory")
	flag.IntVar(&cfg.Limit, "limit", scheduler.DefaultLimit, "concurrent turns")
	flag.DurationVar(&cfg.Timeout, "timeout", runtime.DefaultTimeout, "per-turn timeout")
	modelFlags(flag.CommandLine, &cfg)
	flag.Parse()
	if flag.NArg() != 0 {
		log.Fatal("unexpected positional arguments")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, cfg); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, cfg config.Agent) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	webURL, err := uiswitch.Origin(cfg.WebURL)
	if err != nil {
		return fmt.Errorf("web-url: %w", err)
	}
	command, err := config.TasqCommand()
	if err != nil {
		return err
	}
	home, err := config.EnsureHome()
	if err != nil {
		return err
	}
	path := config.AgentDBPath(home)
	lock, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return fmt.Errorf("lock agent database: %w", err)
	}
	listener, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		return err
	}
	defer listener.Close()
	db, err := store.Open(ctx, path)
	if err != nil {
		return fmt.Errorf("open agent database: %w", err)
	}
	defer db.Close()
	codexWorkDir := filepath.Join(config.SystemDir(home), "agent-codex")
	if err := os.MkdirAll(codexWorkDir, 0700); err != nil {
		return err
	}
	client := codex.New(0, codexWorkDir)
	defer client.Close()
	rc := runtime.Config{
		Limit: cfg.Limit, Timeout: cfg.Timeout, Model: cfg.Model, ReasoningEffort: cfg.ReasoningEffort,
		BinDir: cfg.BinDir, TrackerURL: cfg.TrackerURL, Development: command == "tqdev",
	}
	rt, err := runtime.New(ctx, db, client, rc)
	if err != nil {
		return fmt.Errorf("recover agent: %w", err)
	}
	handler := api.New(projectLookup(rc), projectList(rc, command), db, time.Now, time.Local, rt, func(ctx context.Context, p, t, id int64) (store.Run, error) {
		result, err := rt.Cancel(ctx, p, t, id)
		if errors.Is(err, runtime.ErrFinished) {
			return store.Run{}, sql.ErrNoRows
		}
		return result, err
	})
	current, err := config.NewCurrentServiceState(listener.Addr().String(), path)
	if err != nil {
		return err
	}
	if err := config.UpdateState(func(state *config.State) error {
		state.Agent = &current
		return nil
	}); err != nil {
		return err
	}
	defer func() {
		if err := config.UpdateState(func(state *config.State) error {
			if state.Agent != nil && state.Agent.HasSameProcessIdentity(current) {
				state.Agent = nil
			}
			return nil
		}); err != nil {
			log.Printf("clear agent state: %v", err)
		}
	}()
	log.Printf("agent listening on %s", listener.Addr())
	return serve(ctx, listener, uiswitch.Handler(agentHandler(handler), "agent", webURL), rt)
}

func projectList(cfg runtime.Config, command string) api.ProjectList {
	return func(ctx context.Context) ([]api.Project, error) {
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, filepath.Join(cfg.BinDir, command), "--api-url="+cfg.TrackerURL, "--output=json", "project", "list")
		cmd.Env = []string{}
		data, err := cmd.Output()
		if err != nil {
			return nil, err
		}
		var projects []api.Project
		if err := json.Unmarshal(data, &projects); err != nil {
			return nil, err
		}
		return projects, nil
	}
}

func projectLookup(cfg runtime.Config) api.ProjectLookup {
	return func(ctx context.Context, id int64) error {
		e, err := tools.New(id, cfg.BinDir, cfg.TrackerURL, cfg.Development)
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		found, err := e.ProjectExists(ctx)
		if err != nil {
			return err
		}
		if !found {
			return sql.ErrNoRows
		}
		return nil
	}
}

func serve(parent context.Context, l net.Listener, h http.Handler, rt *runtime.Runtime) error {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, BaseContext: func(net.Listener) context.Context { return ctx }}
	httpDone, workerDone := make(chan error, 1), make(chan error, 1)
	go func() {
		err := srv.Serve(l)
		if err == http.ErrServerClosed {
			err = nil
		}
		httpDone <- err
		cancel()
	}()
	go func() {
		err := rt.Run(ctx)
		if err == context.Canceled {
			err = nil
		}
		workerDone <- err
		cancel()
	}()
	<-ctx.Done()
	drain, stop := context.WithTimeout(context.Background(), 12*time.Second)
	defer stop()
	err := srv.Shutdown(drain)
	if err != nil {
		srv.Close()
	}
	return errors.Join(err, <-httpDone, <-workerDone)
}
