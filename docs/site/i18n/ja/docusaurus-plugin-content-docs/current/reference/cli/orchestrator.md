---
id: orchestrator
title: tq orchestrator
---

# tq orchestrator

[tq service start](service.md#service-start) で Orchestrator も起動します。個別に操作するときに使います。

[共通オプションと出力形式](../cli-reference.md#output)

## `tq orchestrator status` {#orchestrator-status}

ローカルの Orchestrator の状態を表示します。

**構文**

```text
tq orchestrator status
```

**使用例**

```sh
tq orchestrator status
```

## `tq orchestrator start` {#orchestrator-start}

Orchestrator だけを起動します。ローカルの Issue Tracker が起動済みで、Orchestrator のデータベースが最新である必要があります。

**構文**

```text
tq orchestrator start
```

**使用例**

```sh
tq orchestrator start
```

## `tq orchestrator stop` {#orchestrator-stop}

Orchestrator の終了を依頼します。他のサービスは稼働を続けます。

**構文**

```text
tq orchestrator stop
```

**使用例**

```sh
tq orchestrator stop
```
