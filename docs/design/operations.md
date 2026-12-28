# Tasq Operations

This document covers the local development environment, verification commands, and open design decisions. For ownership boundaries and component responsibilities, see [architecture.md](architecture.md). For the user-facing API surface, see [api.md](api.md).

## Development Environment

Docker Compose keeps local development in one long-lived `dev` container and a standalone OpenAPI UI container. The issue-tracker listens on container port `8080`, the orchestrator listens on container port `8081`, Agent listens on loopback port `8082`, and the Go Web server listens on container port `3000` inside `dev`.

For host startup, follow [Installation](../site/docs/getting-started/install.md). The launcher checks all four executables and all three database schemas before starting services. It rejects a second start while a service is running. Use `tq orchestrator start` only to restart a stopped Orchestrator with a running tracker.

Recommended commands:

- `make run-issue-tracker`
- `make run-orchestrator`
- `make dev-up`
- `make run-agent`
- `make run-web`
- `make run-tui`
- `make dev-ports`
- `make dev-codex-login`

For the `tq` command contract, see the user-facing [CLI Reference](../site/docs/reference/cli-reference.md). The Compose-specific invocation is documented in [tq in the Compose Development Environment](../references/tq.md); the [Makefile Reference](../references/makefile.md) lists development targets.

`make build-tq` builds the host `tq` binary at `./bin/tq` and injects the current short commit hash into `tq version` through the shared build-info ldflags variable used by release builds.

`make dev-up` starts the OpenAPI UI and launches the issue-tracker, orchestrator, agent, and web-ui inside the `dev` container. Runtime state is stored under `$TQ_HOME`, which defaults to `/workspace/.tasq` inside the container. The `run-all` step applies migrations explicitly before starting services. `make dev-codex-login` uses device auth and persists Codex authentication in the `codex-home` Docker volume.

## Verification

Current verification commands:

```sh
go test ./...
```

```sh
cd cmd/web/frontend
npm run typecheck
npm run build
```

Manual verification:

1. Start the dev environment with `make dev-up`.
2. Create and update issues through the UI or `tq`.
3. Confirm the issue-tracker summary reflects issue status changes.
4. Confirm orchestrator runtime inspection is available through the printed orchestrator URL.

The Web server proxies `/tracker/*` to the issue-tracker and `/orchestrator/*` to the orchestrator. In Compose, `make run-web` starts the Web server with backend URLs pointing at `127.0.0.1:8080` and `127.0.0.1:8081` inside the dev container.

## Open Decisions

- Whether external tracker sync belongs inside issue-tracker or behind a provider interface.
- Production authentication, authorization, and network exposure.
- Whether large full-fidelity Codex transcripts should remain in SQLite or move to filesystem artifacts.
