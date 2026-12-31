---
id: web
title: tq web / tui
---

# tq web / tui

Open Tasq in a browser or inspect issues in a terminal.

[Global options and output formats](../cli-reference.md#output)

## `tq web` {#web}

Open the Web URL recorded in local service state. If Web is stopped, [start the services](service.md#service-start) first. Opening the browser requires `open` on macOS or `xdg-open` on Linux.

**Syntax**

```text
tq web
```

**Example**

```sh
tq web
```

## `tq tui` {#tui}

Open the experimental read-only terminal UI. Aliases are `tq console` and `tq c`. Requires a terminal and text output. Shows issues, comments, artifacts and available run state.

**Syntax**

```text
tq tui [--orchestrator-url URL]
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--orchestrator-url` | URL | No | Local state | Explicit Orchestrator endpoint for a remote pairing |

Automatic discovery requires local state matching the selected Issue Tracker.

**Example**

```sh
tq tui
```
