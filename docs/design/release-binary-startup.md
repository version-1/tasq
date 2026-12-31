# Release Binary Startup Notes

Japanese counterpart: [release-binary-startup.ja.md](release-binary-startup.ja.md).

## Release artifacts

The four-service build packages `tq`, `issue-tracker`, `orchestrator`, `agent` and `web`.
Build both apps with `npm run build:apps` in `cmd/web/frontend` before GoReleaser runs. Web embeds the frontend, so users need neither Node.js nor a separate frontend directory.

## Managed startup

The installer puts `tq` in the public install directory and all four services in `$TQ_HOME/system/bin`. The launcher checks those exact paths. If a binary is missing or not executable, reinstall the matching bundle with the same home.

Follow [Installation](../site/docs/getting-started/install.md) for the migration order, port selection and startup checks. Use [Configuration](../site/docs/reference/configuration.md) to locate databases, logs and discovery state.

Check the issue list in Web and task list in Agent. Switch both ways from the sidebar and verify that Web’s `-agent-url` and Agent’s `-web-url` use the actual ports.
