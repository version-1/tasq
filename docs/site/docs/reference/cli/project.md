---
id: project
title: tq project
---

# tq project

Manage repositories and execution settings. See [Manage Projects](../../guides/project-management.md) for migration and recovery steps.

See [global options and arguments](../cli-reference.md). Replace example keys and IDs with your own values.

## `tq project list` {#project-list}

List projects with numeric IDs, keys, states and remotes.

**Syntax**

```text
tq project list [--all]
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--all` | bool | No | `false` | Include archived projects |

**Example**

```sh
tq project list --all
```

## `tq project add` {#project-add}

Register an SSH or HTTPS URL, or read Git origin from a local directory (default `.`). Tasq leaves the checkout untouched and prepares a separate repository asynchronously.

**Syntax**

```text
tq project add [URL or path] [--slug <key>] [--base <branch>]
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--slug` | string | No | Repository name | Unique, immutable project key |
| `--base` | string | No | Remote default | Base branch |

Duplicate URLs trigger a warning and require a different key.

**Example**

```sh
tq project add . --slug tasq-todo --base main
```

## `tq project use` {#project-use}

Save a fallback project in the current Tasq home. An explicit key, managed directory or matching origin takes precedence.

**Syntax**

```text
tq project use (<key> | --project <key>)
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--project` | string | Conditional | — | Supply a key as a flag or positional argument, never both |

**Example**

```sh
tq project use tasq-todo
```

## `tq project status` {#project-status}

Show state, operation and failure reason. Wait for `pending` or `cloning` to become `ready`. Specify a key to inspect an archived project.

**Syntax**

```text
tq project status [<key> | --project <key>]
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--project` | string | No | [Auto](../cli-reference.md#environment) | Use a key instead of a positional key |

**Example**

```sh
tq project status tasq-todo
```

## `tq project sync` {#project-sync}

Request a fetch. Existing worktrees are not rebased.

**Syntax**

```text
tq project sync [<key> | --project <key>]
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--project` | string | No | [Auto](../cli-reference.md#environment) | Use a key instead of a positional key |

**Example**

```sh
tq project sync tasq-todo
```

## `tq project retry` {#project-retry}

Retry failed preparation after correcting the cause.

**Syntax**

```text
tq project retry [<key> | --project <key>]
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--project` | string | No | [Auto](../cli-reference.md#environment) | Use a key instead of a positional key |

**Example**

```sh
tq project retry tasq-todo
```

## `tq project check` {#project-check}

Check a managed project’s status or validate legacy workflow files.

**Syntax**

```text
tq project check [<key>]
```

**Example**

```sh
tq project check tasq-todo
```

## `tq project settings` {#project-settings}

Read overrides and effective settings. Supply a JSON object to change fields. `null` restores inheritance. See [Workflow Configuration](../../guides/workflow-configuration.md).

**Syntax**

```text
tq project settings [--global | --project <key> | <key>] [--patch <json>]
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--project` | string | No | [Auto](../cli-reference.md#environment) | Use a key instead of a positional key |
| `--global` | bool | No | `false` | Global settings only. Cannot select a project. |
| `--patch` | JSON | No | — | Change the supplied fields |

**Example**

```sh
tq project settings --project tasq-todo
```

Example change to a project limit

```sh
tq project settings --project tasq-todo --patch '{"max_concurrent_agents":2}'
```

## `tq project migrate` {#project-migrate}

Queue migration of legacy projects. IDs, issues, comments and history are retained. Database workflow settings are imported where supported. Existing overrides win. Managed projects are skipped.

**Syntax**

```text
tq project migrate [--dry-run] [--project <key>]
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--dry-run` | bool | No | `false` | Preview mapping and warnings only |
| `--project` | string | No | All legacy projects | Limit to one key |

Stop old workers first. Unpushed changes and worktrees are not copied. The preview checks local origin refs without fetching.

**Example**

```sh
tq project migrate --dry-run --project legacy
```

## `tq project remove` {#project-remove}

Archive a managed project. **For legacy projects this deletes data.** For a managed project, enter the key to confirm.

**Syntax**

```text
tq project remove [-y] <key>
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `-y` | bool | No | `false` | Skip confirmation |

**Example**

```sh
tq project remove "$PROJECT_KEY"
```

## `tq project restore` {#project-restore}

Prepare an archived project again. Follow progress with `tq project status`.

**Syntax**

```text
tq project restore (<key> | --project <key>)
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--project` | string | Conditional | — | Supply a key as a flag or positional argument, never both |

**Example**

```sh
tq project restore "$PROJECT_KEY"
```

## `tq project purge` {#project-purge}

**Permanently delete local data and history** for an archived project. Uncommitted or unpushed changes block deletion. The remote stays intact.

**Syntax**

```text
tq project purge [-y] (<key> | --project <key>)
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--project` | string | Conditional | — | Supply a key as a flag or positional argument, never both |
| `-y` | bool | No | `false` | Skip confirmation |

**Example**

```sh
tq project purge "$PROJECT_KEY"
```
