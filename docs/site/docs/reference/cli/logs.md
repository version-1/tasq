---
id: logs
title: tq logs
---

# tq logs

Inspect local files under `$TQ_HOME/system/log/`.

[Global options and output formats](../cli-reference.md#output)

## `tq logs` {#logs}

Choose `issue-tracker` (alias `tracker`), `orchestrator`, `agent` or `web`. JSON output is unsupported.

**Syntax**

```text
tq logs <service> [-n <lines>] [-f]
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `-n` | int | No | `1000` | Number of trailing lines, zero or more |
| `-f` | bool | No | `false` | Follow appended lines until interrupted |

**Example**

```sh
tq logs orchestrator -n 50 -f
```
