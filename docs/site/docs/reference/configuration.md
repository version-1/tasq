---
id: configuration
title: Configuration
sidebar_position: 3
---

# Configuration

Tasq uses `TQ_HOME` as its local home directory for machine-level configuration, runtime state, service logs, and SQLite data.

By default, `TQ_HOME` resolves to `~/.tasq`. For repository-local development, set it to a workspace directory.

```sh
export TQ_HOME="$PWD/.tasq"
```

The `dev` build profile defaults to `~/.tasq-dev`. An explicit `TQ_HOME` always wins. The launcher passes the resolved home to all four services. Keep development and release homes separate.

## Directory Layout

```text
$TQ_HOME/
├── config/
│   └── config.yaml
└── system/
    ├── state.json
    ├── log/
    │   ├── issue-tracker.log
    │   ├── orchestrator.log
    │   ├── agent.log
    │   └── web.log
    └── data/
        ├── issues.sqlite
        ├── orchestrator.sqlite
        ├── agent.sqlite
        └── attachments/
```

`config/` is user-editable. `system/` is managed by Tasq processes.

Run `tq config` to inspect the version, build profile, `TQ_HOME` override, resolved home, configuration path, and resolved values. Use `tq --output json config` for machine-readable output.

## config.yaml

```yaml
author: "jiro"
max_concurrent_agents: 3
```

| Field | Default | Description |
| --- | ---: | --- |
| `author` | `$USER` | Default comment author when `--author` and `TQ_AUTHOR` are not set. |
| `max_concurrent_agents` | `10` | Legacy setting. Configure concurrency in the DB. |

## state.json

Running services write discovery metadata to `system/state.json`.

```json
{
  "issue_tracker": {
    "pid": 12345,
    "addr": "127.0.0.1:37651",
    "db": "/Users/me/.tasq/system/data/issues.sqlite",
    "started_at": "2026-06-01T10:00:00Z"
  },
  "orchestrator": {
    "pid": 12346,
    "addr": "http://127.0.0.1:37652",
    "db": "/Users/me/.tasq/system/data/orchestrator.sqlite",
    "started_at": "2026-06-01T10:00:01Z"
  },
  "agent": {
    "pid": 12348,
    "addr": "127.0.0.1:37654",
    "db": "/Users/me/.tasq/system/data/agent.sqlite",
    "started_at": "2026-06-01T10:00:03Z"
  },
  "web": {
    "pid": 12347,
    "addr": "127.0.0.1:37653",
    "started_at": "2026-06-01T10:00:02Z"
  }
}
```

## Resolution Order

| Value | Resolution |
| --- | --- |
| Issue-tracker API URL | `--api-url`, `TQ_API_URL`, `state.json`, `http://localhost:37651` |
| Web UI URL | `tq web` reads the URL from the `web` entry in `state.json`. If the Web UI is stopped, `tq web` exits with an error. Run `tq service start` manually, then retry `tq web`. |
| Comment author | `--author`, `TQ_AUTHOR`, `config.yaml author`, `$USER` |
| Orchestrator concurrency | Global and project limits in the DB |

Agent task commands require `--agent-url` or `TQ_AGENT_URL`. See [Agent tasks](../guides/agent-tasks.md).
