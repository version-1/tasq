---
id: configuration
title: Configuration
sidebar_position: 3
---

# Configuration

Use `tq config` to inspect the local installation. Use `tq project settings` to inspect or change how Orchestrator runs issues.

| What to check | Command |
| --- | --- |
| [Home directory and local configuration](#configyaml) | `tq config` |
| [Global execution settings](#settings) | `tq project settings --global` |
| [Effective settings for one project](#settings) | `tq project settings --project demo` |
| [Running services and actual ports](#resolution-order) | `tq service status` |

Replace `demo` with the project key shown by `tq project list`.

## Local configuration {#configyaml}

`tq config` shows the build version and profile, the `TQ_HOME` override, the resolved home, and the path and values of `config.yaml`. For scripts, use `tq --output json config`. In JSON, `tqHome` is `null` when no override is set. `home` is the actual directory.

### Choose a home directory

A nonempty `TQ_HOME` takes precedence over the build default. The release CLI uses `~/.tasq` and the development CLI (`tqdev`) uses `~/.tasq-dev`. Keep them separate. A relative path is resolved from the current working directory, so use an absolute path for a persistent override.

```sh
export TQ_HOME="$HOME/tasq-data"
```

Set this before [installation](../getting-started/install.md#directories) and use the same home for migrations, startup and CLI commands. The launcher passes it to all four services. Changing the variable does not move installed binaries, databases or worktrees.

### `config/config.yaml`

The file is optional. To set the default comment author, edit `$TQ_HOME/config/config.yaml` under the home shown by `tq config`.

```yaml
author: "jiro"
```

The author is selected in this order, from highest to lowest priority.

`tq comment add --author` → `TQ_AUTHOR` → `config.yaml` (`author`) → `$USER`

:::note
The YAML key `max_concurrent_agents` is a legacy setting. Its default is `10`, also used for nonpositive values. The **Max concurrent agents** line in `tq config` reports this local value. To check or change the limit for managed issues, use [execution settings](#settings).
:::

## Execution settings {#settings}

Issue Tracker stores settings in its database. Each field is resolved independently. A project override wins over a global override, which wins over the built-in default. Changes apply to subsequent dispatches. Active runs keep their initial settings.

```sh
tq project settings --global
tq project settings --project demo
tq --output json project settings --project demo
```

**Overrides** (`overrides`) lists values set at the selected level. **Effective** (`effective`) includes inherited values. Choose either `--global` or `--project` for each command.

### Change or reset a value

To limit `demo` to two simultaneous runs, patch just that field. Other fields are unchanged. The global limit also applies. If only one global slot is free, at most one new run can start.

```sh
tq project settings --project demo --patch '{"max_concurrent_agents":2}'
```

To remove this override, pass JSON `null`. At project level this restores inheritance. At global level it restores the built-in default.

```sh
tq project settings --project demo --patch '{"max_concurrent_agents":null}'
```

### Global only {#global-settings}

| Key | Default | Type and constraints |
| --- | --- | --- |
| `managed_root` | `$TQ_HOME/projects` | Absolute directory path for repositories and worktrees. The filesystem root is invalid. |
| `branch_template` | `tasq/{project_slug}/issue-{issue_id}` | Branch name template. Include `{issue_id}`. The only other placeholder is `{project_slug}`. The result must be a valid branch name. |
| `retention_days` | `7` | Integer from `0` to `106751`. Days after an issue enters `done` or `cancelled` before its worktree can be cleaned up. Zero removes the waiting period. |

### Global and per project {#project-settings}

| Key | Default | Type and meaning |
| --- | --- | --- |
| `base` | `""` | Base branch for new worktrees. Defaults to the remote default branch. Supply a valid nonempty branch name or reset with `null`. |
| `model` | `""` | Codex model. Supply a nonblank string or reset with `null`. |
| `reasoning_effort` | `""` | `none`, `minimal`, `low`, `medium`, `high`, or `xhigh`. Reset with `null`. |
| `prompt` | `""` | Task prompt template. An empty string uses the built-in prompt. |
| `max_concurrent_agents` | `10` | Positive integer. Maximum concurrent runs at this level. |
| `read_timeout_ms` | `5000` | Codex read timeout. |
| `turn_timeout_ms` | `3600000` | Timeout for one Codex turn. |
| `stall_timeout_ms` | `300000` | Inactivity threshold. A value of zero or less disables stall detection. |
| `hook_timeout_ms` | `60000` | Timeout for each hook. |
| `after_create` | `""` | Initialize a newly created or recreated worktree. |
| `before_run` | `""` | Run before starting or resuming work. |
| `after_run` | `""` | Run after execution. |
| `before_remove` | `""` | Run before worktree removal. |

Timeouts are integers in milliseconds and must be positive except for `stall_timeout_ms`. Hooks are command strings. Use `""` to disable an inherited hook or `null` to inherit it again. See [Workflow Configuration](../guides/workflow-configuration.md) for hook failures and retries.

## Service addresses and precedence {#resolution-order}

The table lists sources from highest to lowest priority. The ports shown are defaults. If a port was busy during startup, check the actual `PORT` column in `tq service status`.

| Service | Default port | How the CLI chooses the address |
| --- | --- | --- |
| Issue Tracker | `37651` | `--api-url` → `TQ_API_URL` → `state.json` (`issue_tracker`) → `http://localhost:37651` |
| Orchestrator | `37652` | For `tq tui` and `tq issue auto-merge`, `--orchestrator-url` → a running local Orchestrator paired with the selected Issue Tracker. |
| Web UI | `37653` | `tq web` reads `web` in `state.json`. If stopped, run `tq service start` first. |
| Agent Service | `37654` | `tq agent task` requires `--agent-url` or `TQ_AGENT_URL`, in that order. It does not infer the address from `state.json`. |

For example, if the `agent` row shows `37654`, list [Agent tasks](../guides/agent-tasks.md) with the following commands. The CLI also contacts Issue Tracker to resolve the project key.

```sh
export TQ_AGENT_URL=http://127.0.0.1:37654
tq agent task list --project demo
```

## Directory layout {#directory-layout}

The paths below are relative to the resolved home. The example uses the default `managed_root` and project key `demo`.

| Path | Contents |
| --- | --- |
| `config/config.yaml` | Optional user settings. |
| `system/bin/` | Installed service binaries. The public CLI defaults to `~/.local/bin/tq`. |
| `system/state.json` | Local service discovery and project selection. |
| `system/log/` | `issue-tracker.log`, `orchestrator.log`, `agent.log`, `web.log`. Read with `tq logs <service>`. |
| `system/data/` | `issues.sqlite`, `orchestrator.sqlite`, `agent.sqlite` and `attachments/`. |
| `projects/demo/repo.git` | Managed Git repository. |
| `projects/demo/worktrees/issue-<id>/` | Worktree for one issue. |

### Runtime state {#statejson}

Tasq manages `system/`. Use CLI commands to change settings or restart services instead of editing `state.json` or SQLite files directly.

- `issue_tracker`, `orchestrator`, `web`, and `agent` record the process ID (`pid`), address (`addr`), start time (`started_at`), and database path (`db`) where applicable. Tasq uses `process_started_at` and `executable` to identify the process.
- `selected_project` stores the fallback key set by `tq project use demo`. Commands such as `tq issue create` look for an explicit `--project`, a managed directory, or a matching Git `origin` before using this key. See [Manage Projects](../guides/project-management.md).
