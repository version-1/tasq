---
id: issue
title: tq issue
---

# tq issue

Create, queue and review issues. See the [Agent Tutorial](../../getting-started/agent-tutorial.md) for an end-to-end example.

See [global options and arguments](../cli-reference.md). Replace example keys and IDs with your own values.

## `tq issue list` {#issue-list}

List issues for the selected project. Without a resolved project, returns issues across projects.

**Syntax**

```text
tq issue list [--project <key>]
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--project` | string | No | [Auto](../cli-reference.md#environment) | Project key |

**Example**

```sh
tq issue list --project tasq-todo
```

## `tq issue get` {#issue-get}

Show one issue. JSON includes the project key, status and priority.

**Syntax**

```text
tq issue get <issue-id>
```

**Example**

```sh
tq --output json issue get 101
```

JSON excerpt

```json
{"id":101,"projectKey":"tasq-todo","title":"Todo list","status":"ready","priority":"high"}
```

## `tq issue create` {#issue-create}

Create an issue in a resolved project. Use `--project` if automatic selection fails.

**Syntax**

```text
tq issue create [--project <key>] --title <title> [options]
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--title` | string | Yes | — | Issue title |
| `--description` | string | No | — | Markdown description |
| `--status` | enum | No | `backlog` | Issue status |
| `--priority` | enum | No | `normal` | Priority |
| `--assignee` | string | No | — | Assignee |
| `--dependency` | IDs | No | — | Comma-separated prerequisite IDs |
| `--attach` | path | No | — | PNG, JPEG, GIF or WebP |
| `--project` | string | Conditional | [Auto](../cli-reference.md#environment) | Project key |

Dependencies must be distinct positive integers. `--attach` appends an `attachment://` Markdown reference. If writing that reference fails after upload, the CLI removes the upload.

**Example**

```sh
tq issue create --project tasq-todo --title "Todo list" --dependency 101,102 --priority high
```

| Status | Meaning |
| --- | --- |
| `backlog` | Not queued |
| `ready` | Waiting for dependencies or dispatch |
| `in_progress` | In progress |
| `review` | Awaiting review |
| `done` | Completed |
| `blocked` | Waiting for intervention |
| `failed` | Failed |
| `cancelled` | Cancelled |
| `duplicate` | Duplicate |

Priority from lowest to highest is `low`, `normal` (default), `high`, `urgent`. A dependency is satisfied in `done`, `cancelled` or `duplicate`. A PR in `review` still blocks its dependents.

## `tq issue update` {#issue-update}

Change at least one field. Omitted fields keep their values.

**Syntax**

```text
tq issue update <issue-id> [options]
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--title` | string | No | — | Issue title |
| `--description` | string | No | — | Markdown description |
| `--status` | enum | No | — | Issue status |
| `--priority` | enum | No | — | Priority |
| `--assignee` | string | No | — | Assignee |
| `--dependency` | IDs | No | — | Comma-separated prerequisite IDs |
| `--attach` | path | No | — | PNG, JPEG, GIF or WebP |
| `--clear-dependencies` | bool | No | `false` | Remove every dependency |

`--dependency` replaces the full list. An empty value is invalid. Use `--clear-dependencies` alone to clear it.

**Example**

```sh
tq issue update "$ISSUE_ID" --dependency 101,102 --priority urgent
```

## Status transitions {#transitions}

| Action | From | To |
| --- | --- | --- |
| `start` | `ready`, `blocked` | `in_progress` |
| `submit-review` | `in_progress` | `review` |
| `approve` | `review` | `done` |
| `reopen` | `blocked`, `failed`, `cancelled`, `done`, `review` | `ready` |

These actions check the current state. `ready`, `draft`, `close`, `cancel` and `update --status` directly request a status change.

## `tq issue start` {#issue-start}

Mark a ready or blocked issue as in progress. To queue work for Orchestrator, use `ready`.

**Syntax**

```text
tq issue start <issue-id>
```

**Example**

```sh
tq issue start "$ISSUE_ID"
```

## `tq issue submit-review` {#issue-submit-review}

Move work in progress to review.

**Syntax**

```text
tq issue submit-review <issue-id>
```

**Example**

```sh
tq issue submit-review "$ISSUE_ID"
```

## `tq issue approve` {#issue-approve}

Move a reviewed issue to `done`. This does not merge the GitHub PR.

**Syntax**

```text
tq issue approve <issue-id>
```

**Example**

```sh
tq issue approve "$ISSUE_ID"
```

## `tq issue reopen` {#issue-reopen}

Return an eligible issue to `ready` using the [transition table](#transitions).

**Syntax**

```text
tq issue reopen <issue-id>
```

**Example**

```sh
tq issue reopen "$ISSUE_ID"
```

## `tq issue ready` {#issue-ready}

Set `ready` so Orchestrator can dispatch the issue after prerequisites finish.

**Syntax**

```text
tq issue ready <issue-id>
```

**Example**

```sh
tq issue ready "$ISSUE_ID"
```

## `tq issue draft` {#issue-draft}

Return the issue to `backlog`.

**Syntax**

```text
tq issue draft <issue-id>
```

**Example**

```sh
tq issue draft "$ISSUE_ID"
```

## `tq issue close` {#issue-close}

Set `done` directly. For a review handoff use `approve`.

**Syntax**

```text
tq issue close <issue-id>
```

**Example**

```sh
tq issue close "$ISSUE_ID"
```

## `tq issue cancel` {#issue-cancel}

Set `cancelled`. This can unblock dependent issues.

**Syntax**

```text
tq issue cancel <issue-id>
```

**Example**

```sh
tq issue cancel "$ISSUE_ID"
```

## `tq issue report-failure` {#issue-report-failure}

Report a failure once per operation ID. Reuse the same nonempty ID when retrying the report.

**Syntax**

```text
tq issue report-failure <issue-id> <operation-id> <reason>
```

**Example**

```sh
tq issue report-failure "$ISSUE_ID" "$OPERATION_ID" "Build failed"
```

## `tq issue rename` {#issue-rename}

Replace the title.

**Syntax**

```text
tq issue rename <issue-id> <title>
```

**Example**

```sh
tq issue rename "$ISSUE_ID" "Add todo filtering"
```

## `tq issue edit` {#issue-edit}

Replace the description.

**Syntax**

```text
tq issue edit <issue-id> <description>
```

**Example**

```sh
tq issue edit "$ISSUE_ID" "Filter active and completed todos."
```

## `tq issue auto-merge` {#issue-auto-merge}

Without a mode flag, request [Auto Merge](../../guides/web-ui-operations.md#auto-merge) for a `review` issue with a registered GitHub PR. `--status` and `--stop` are mutually exclusive.

**Syntax**

```text
tq issue auto-merge <issue-id> [--status | --stop] [--orchestrator-url URL]
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--status` | bool | No | `false` | Inspect only |
| `--stop` | bool | No | `false` | Stop monitoring |
| `--orchestrator-url` | URL | No | Local state | Orchestrator endpoint |

**Example**

```sh
tq issue auto-merge 101 --status
```

## `tq issue watch` {#issue-watch}

Poll the runnable queue. After a transient API error, emit an error and keep polling. Output is NDJSON regardless of `--output`.

**Syntax**

```text
tq issue watch [--interval <seconds>] [--seen-ttl <seconds>] [--verbose]
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--interval` | int | No | `30` | Positive polling interval in seconds |
| `--seen-ttl` | int | No | `900` | Suppress repeats for this many seconds, longer than the interval |
| `--verbose` | bool | No | `false` | Include info messages |

**Example**

```sh
tq issue watch --interval 15 --seen-ttl 300 --verbose
```

Example lines with an abbreviated issue body

```text
{"type":"info","body":"polling started (interval=15s, seen-ttl=5m0s, source=queue.queued)"}
{"type":"event","eventType":"issue-ready","body":{"id":101,"status":"ready"}}
```
