---
id: orchestrator
title: tq orchestrator
---

# tq orchestrator

[tq service start](service.md#service-start) already starts Orchestrator. Use these commands to control only that service.

[Global options and output formats](../cli-reference.md#output)

## `tq orchestrator status` {#orchestrator-status}

Report the local Orchestrator state.

**Syntax**

```text
tq orchestrator status
```

**Example**

```sh
tq orchestrator status
```

## `tq orchestrator start` {#orchestrator-start}

Start Orchestrator only. Requires a running local Issue Tracker and an up-to-date Orchestrator database.

**Syntax**

```text
tq orchestrator start
```

**Example**

```sh
tq orchestrator start
```

## `tq orchestrator stop` {#orchestrator-stop}

Request a graceful shutdown. Other local services stay up.

**Syntax**

```text
tq orchestrator stop
```

**Example**

```sh
tq orchestrator stop
```
