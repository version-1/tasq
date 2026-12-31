---
id: cli-reference
title: CLI Reference
sidebar_label: Overview
---

# CLI Reference

Choose a command group or run `tq --help`. For a first run, follow [Installation](../getting-started/install.md) and the [Agent Tutorial](../getting-started/agent-tutorial.md).

## Commands by resource {#commands}

| Command | Purpose |
| --- | --- |
| <a id="issue-commands"></a>[tq issue](cli/issue.md) | Create, prioritize, queue and review issues |
| <a id="project-and-workflow-commands"></a>[tq project](cli/project.md) | Register a repository, sync and configure managed runs |
| <a id="comment-commands"></a>[tq comment](cli/comment.md) | Post progress, blockers and handoffs |
| <a id="artifact-commands"></a>[tq artifact](cli/artifact.md) | Link PRs, Markdown documents and reports |
| <a id="agent-tasks"></a>[tq agent](cli/agent.md) | Schedule tasks and inspect runs |
| <a id="runtime-commands"></a>[tq service](cli/service.md) | Manage all four services |
| [tq orchestrator](cli/orchestrator.md) | Manage Orchestrator separately |
| [tq logs](cli/logs.md) | Read or follow logs |
| [tq migrate](cli/migrate.md) | Manage local database migrations |
| [tq config](cli/config.md) | Inspect resolved configuration |
| [tq update](cli/update.md) | Install a release |
| [tq web / tui](cli/web.md) | Open the browser or terminal UI |
| <a id="raw-api-command"></a>[tq api](cli/api.md) | Send an allowed Issue Tracker request |
| [tq workflow](cli/workflow.md) | Legacy database records only |
| [tq version](#version) | Print the installed version |

## Global form {#global-form}

```text
tq [--api-url URL] [--output text|json] <command> [arguments] [options]
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--api-url` | URL | No | `TQ_API_URL` | Issue Tracker endpoint |
| `--output` | enum | No | `text` | `text` or `json` |

Angle brackets mark required values. Square brackets mark optional arguments. Replace the entire placeholder, including brackets. Examples using shell variables expect you to set them first.

## Keys and IDs {#ids}

| Argument | Example | Where to look |
| --- | --- | --- |
| `<key>` | `tasq-todo` | `tq project list` → KEY |
| `<project-id>` | `1` | `tq project list` → ID |
| `<issue-id>` | `101` | `tq issue list --project tasq-todo` |
| `<document-id>` | `$DOC_ID` | `tq artifact document list 1` |
| `<task-id>` | `7` | `tq agent task list --project tasq-todo` |
| `<run-id>` | `10` | `tq agent task runs 7 --project tasq-todo` |

Use positive integers without `#` for numeric IDs. Keep document IDs exactly as returned. `--project` accepts a key. Document commands take a numeric project ID.

## Environment and project selection {#environment}

| Setting | Resolution order or default |
| --- | --- |
| Issue Tracker | `--api-url` → `TQ_API_URL` → `$TQ_HOME/system/state.json` → `http://localhost:37651` |
| Agent | `--agent-url` → `TQ_AGENT_URL` (required) |
| `TQ_HOME` | `~/.tasq` (release), `~/.tasq-dev` (tqdev) |
| Author | `--author` → `TQ_AUTHOR` → `author` → `USER` |

Issue creation and listing, project status, sync, retry and settings resolve an explicit key first, then the managed directory, Git origin and finally `tq project use`. Specify a key if multiple projects share an origin. Keep release and development homes separate.

## Output and exit codes {#output}

```sh
tq --output json issue list --project tasq-todo
```

Example JSON array with selected fields.

```json
[{"id":101,"projectKey":"tasq-todo","title":"Todo list","status":"ready","priority":"high"}]
```

Use JSON for scripts where supported. `issue watch` emits NDJSON, `api` returns raw bytes, and `logs` and `tui` require text. `version`, `web` and the update progress messages are text. See [output examples](../guides/tq-output-stories.md).

| Exit | Meaning |
| --- | --- |
| `0` | Success |
| `1` | Execution, transport or API failure |
| `2` | Usage or argument error |

## `tq version` {#version}

Print the CLI version and build information.

**Syntax**

```text
tq version
```

**Example**

```sh
tq version
```
