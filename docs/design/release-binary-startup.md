# Release Binary Startup Notes

Japanese counterpart: [release-binary-startup.ja.md](release-binary-startup.ja.md).

## Release artifacts

The four-service build packages `tq`, `issue-tracker`, `orchestrator`, `agent` and `web`.
Build `cmd/web/frontend/apps/issue-tracker/dist` before GoReleaser runs. Web embeds the frontend, so users need neither Node.js nor a separate frontend directory.

## Managed startup

The installer puts `tq` in the public install directory and all four services in `$TQ_HOME/system/bin`. The launcher checks those exact paths. If a binary is missing or not executable, reinstall the matching bundle with the same home.

Follow [Installation](../site/docs/getting-started/install.md) for the migration order, port selection and startup checks. Use [Configuration](../site/docs/reference/configuration.md) to locate databases, logs and discovery state.

Web receives the tracker and Agent URLs from the launcher. Without `-agent-url`, Web returns 503 for `/agent/`. For a binary smoke test, check the embedded UI, issue list and [Agent tasks](../site/docs/guides/agent-tasks.md) through Web. A running process alone does not verify the proxy.
