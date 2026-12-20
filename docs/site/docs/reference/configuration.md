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

Development binaries may embed a lowercase build profile such as `dev`, which changes the default home to `~/.tasq-dev`. An explicit `TQ_HOME` always wins. All sibling executables must use the same profile so `tq`, issue-tracker, orchestrator, and Web UI discover the same state.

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
    │   └── web.log
    └── data/
        ├── issues.sqlite
        ├── orchestrator.sqlite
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
| `max_concurrent_agents` | `10` | Machine-wide limit on concurrent agent runs. |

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
| Orchestrator concurrency | The lower of `max_concurrent_agents` in `config.yaml` and `agent.max_concurrent_agents` in `WORKFLOW.md` |

For example, set `max_concurrent_agents` to `3` in `config.yaml` as shown above.
If you set `agent.max_concurrent_agents` to `5` in the YAML front matter of `WORKFLOW.md`, at most 3 agents can run at once.
Lower the workflow limit to `2` and the effective limit drops to 2.
