---
id: service
title: tq service
---

# tq service

Manage the four local services together. See [Installation](../../getting-started/install.md#services) for database preparation.

[Global options and output formats](../cli-reference.md#output)

## `tq service start` {#service-start}

Start Issue Tracker, Orchestrator, Web and Agent. Apply [migrations](migrate.md) first. If a default port is busy, review the alternative ports proposed for all four services.

**Syntax**

```text
tq service start [-y]
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `-y` | bool | No | `false` | Accept fallback ports without prompting |

**Example**

```sh
tq service start
```

## `tq service status` {#service-status}

Show each service’s state, PID, actual port and uptime. Use the `agent` port for `TQ_AGENT_URL`.

**Syntax**

```text
tq service status
```

**Example**

```sh
tq --output json service status
```

JSON excerpt for a running service

```json
[{"name":"agent","state":"running","pid":12004,"port":37654}]
```

## `tq service stop` {#service-stop}

Stop Web, Agent, Orchestrator and Issue Tracker in order. Wait for ongoing work to finish first.

**Syntax**

```text
tq service stop
```

**Example**

```sh
tq service stop
```
