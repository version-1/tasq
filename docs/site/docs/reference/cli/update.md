---
id: update
title: tq update
---

# tq update

Update the CLI and local service binaries together. Read [Update Tasq](../../guides/update-tasq.md) first, especially when upgrading from v0.6.1 or earlier.

[Global options and output formats](../cli-reference.md#output)

## `tq update` {#update}

Wait for active work to finish. Confirm the current and target versions before stopping services. The updater installs and verifies the release, migrates all three databases and starts all four services.

**Syntax**

```text
tq update [-y] [--tag <tag>]
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `-y` | bool | No | `false` | Skip confirmation only |
| `--tag` | string | No | Latest stable | Release or prerelease tag |

Run from a user shell. Updates are unavailable in Orchestrator-managed runs and builds with a nonempty profile such as `tqdev`. A migration failure leaves services stopped.

**Example**

```sh
tq update
```

Check the result with [tq version](../cli-reference.md#version) and [tq service status](service.md#service-status).
