---
id: migrate
title: tq migrate
---

# tq migrate

Manage database schema changes in the active Tasq home. For first startup, apply Issue Tracker, Orchestrator and Agent migrations in that order. To migrate a project instead, see [project migrate](project.md#project-migrate).

[Global options and output formats](../cli-reference.md#output)

## `tq migrate` {#migrate}

Apply pending Issue Tracker migrations. `tq migrate up` is equivalent.

**Syntax**

```text
tq migrate
```

**Example**

```sh
tq migrate
```

## `tq migrate orchestrator` {#migrate-orchestrator}

Apply pending Orchestrator migrations only. This target has no `down` or `status` subcommand.

**Syntax**

```text
tq migrate orchestrator
```

**Example**

```sh
tq migrate orchestrator
```

## `tq migrate agent` {#migrate-agent}

Apply pending Agent migrations. `tq migrate agent up` is equivalent.

**Syntax**

```text
tq migrate agent
```

**Example**

```sh
tq migrate agent
```

## `tq migrate status` {#migrate-status}

List applied and pending Issue Tracker migrations only.

**Syntax**

```text
tq migrate status
```

**Example**

```sh
tq migrate status
```

## `tq migrate agent status` {#migrate-agent-status}

Show Agent migration status only.

**Syntax**

```text
tq migrate agent status
```

**Example**

```sh
tq migrate agent status
```

## `tq migrate down` {#migrate-down}

Roll back the latest applied Issue Tracker migration only. Back up the database first.

**Syntax**

```text
tq migrate down
```

**Example**

```sh
tq migrate down
```

## `tq migrate agent down` {#migrate-agent-down}

Roll back the latest applied Agent migration only. Back up the database first.

**Syntax**

```text
tq migrate agent down
```

**Example**

```sh
tq migrate agent down
```
