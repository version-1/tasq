---
id: agent
title: tq agent
---

# tq agent

Manage one-time and recurring tasks as an operator. These commands are excluded from AI tools. See [Agent Tasks](../../guides/agent-tasks.md) for setup, conflicts and recovery.

See [global options and arguments](../cli-reference.md). Replace example keys and IDs with your own values.

## Connection and IDs {#connection}

Check `tq service status` and substitute the actual Agent port. All examples below use the environment variable. Issue Tracker resolves the project key using the global `--api-url` settings.

```sh
export TQ_AGENT_URL=http://127.0.0.1:37654
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--project` | string | Yes | — | Project key for every operation |
| `--agent-url` | URL | Conditional | `TQ_AGENT_URL` | Required if the environment variable is unset. Place after the action and IDs. |

Get `TASK_ID` from `list` and `RUN_ID` from `runs`. Set these variables to the intended numeric IDs before using the examples. After a conflict, refresh the task before retrying.

## `tq agent task list` {#agent-task-list}

List tasks and their IDs.

**Syntax**

```text
tq agent task list --project <key> [--agent-url URL]
```

**Example**

```sh
tq agent task list --project tasq-todo
```

## `tq agent task create` {#agent-task-create}

By default the CLI creates an enabled one-shot task that can run immediately. This example creates a disabled task.

**Syntax**

```text
tq agent task create --project <key> [--agent-url URL] --name <name> --instruction <text|-> [options]
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--name` | string | Yes | — | Nonempty task name |
| `--instruction` | string | Yes | — | Instruction text or `-` for stdin with trailing newlines preserved |
| `--enabled` | bool | No | `true` | Use `--enabled=false` to disable |
| `--started-at` | RFC3339 | No | Service time now | Start instant with time zone |
| `--repeat` | bool | No | `false` | Enable a recurring schedule |
| `--cron-formula` | string | Conditional | — | Five numeric cron fields in service local time, required only for recurring tasks |

**Example**

```sh
tq agent task create --project tasq-todo --name Report --instruction 'List open issues' --enabled=false
```

## `tq agent task get` {#agent-task-get}

Check the saved instructions, state and next scheduled time.

**Syntax**

```text
tq agent task get <task-id> --project <key> [--agent-url URL]
```

**Example**

```sh
tq agent task get "$TASK_ID" --project tasq-todo
```

## `tq agent task update` {#agent-task-update}

Change at least one task field. Omitted values are retained. `--repeat=false` clears the cron expression. Omit `--cron-formula` when disabling repetition.

**Syntax**

```text
tq agent task update <task-id> --project <key> [--agent-url URL] [options]
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--name` | string | No | Unchanged | Nonempty task name |
| `--instruction` | string | No | Unchanged | Instruction text or `-` for stdin with trailing newlines preserved |
| `--enabled` | bool | No | Unchanged | Use `--enabled=false` to disable |
| `--started-at` | RFC3339 | No | Unchanged | Start instant with time zone |
| `--repeat` | bool | No | Unchanged | Enable a recurring schedule |
| `--cron-formula` | string | No | Unchanged | Five numeric cron fields in service local time, required only for recurring tasks |

**Example**

```sh
tq agent task update "$TASK_ID" --project tasq-todo --repeat --cron-formula '0 9 * * *' --enabled=false
```

## `tq agent task run` {#agent-task-run}

Request a manual run. A completed one-shot task can run again without changing its schedule.

**Syntax**

```text
tq agent task run <task-id> --project <key> [--agent-url URL]
```

**Example**

```sh
tq agent task run "$TASK_ID" --project tasq-todo
```

## `tq agent task runs` {#agent-task-runs}

List the run history for one task.

**Syntax**

```text
tq agent task runs <task-id> --project <key> [--agent-url URL]
```

**Example**

```sh
tq agent task runs "$TASK_ID" --project tasq-todo
```

## `tq agent task get-run` {#agent-task-get-run}

Read the instruction, result or error for a specific run.

**Syntax**

```text
tq agent task get-run <task-id> <run-id> --project <key> [--agent-url URL]
```

**Example**

```sh
tq --output json agent task get-run "$TASK_ID" "$RUN_ID" --project tasq-todo
```

## `tq agent task cancel` {#agent-task-cancel}

Cancel one queued or running request. Check both IDs first.

**Syntax**

```text
tq agent task cancel <task-id> <run-id> --project <key> [--agent-url URL]
```

**Example**

```sh
tq agent task cancel "$TASK_ID" "$RUN_ID" --project tasq-todo
```

## `tq agent task reset-session` {#agent-task-reset-session}

After the active run finishes, start a fresh conversation for the next run. Earlier answers remain in history.

**Syntax**

```text
tq agent task reset-session <task-id> --project <key> [--agent-url URL]
```

**Example**

```sh
tq agent task reset-session "$TASK_ID" --project tasq-todo
```

## `tq agent task delete` {#agent-task-delete}

**Permanently remove the task, its session and all run history.** Check the task with `get` first.

**Syntax**

```text
tq agent task delete <task-id> --project <key> [--agent-url URL]
```

**Example**

```sh
tq agent task delete "$TASK_ID" --project tasq-todo
```
