---
id: migrate
title: tq migrate
---

# tq migrate

現在のホームのデータベース構造を変更します。初回は Issue Tracker、Orchestrator、Agent の順に適用します。プロジェクトの移行には [project migrate](project.md#project-migrate) を使います。

[共通オプションと出力形式](../cli-reference.md#output)

## `tq migrate` {#migrate}

Issue Tracker の未適用分を反映します。`tq migrate up` と同じです。

**構文**

```text
tq migrate
```

**使用例**

```sh
tq migrate
```

## `tq migrate orchestrator` {#migrate-orchestrator}

Orchestrator の未適用分を反映します。この対象には `down` と `status` はありません。

**構文**

```text
tq migrate orchestrator
```

**使用例**

```sh
tq migrate orchestrator
```

## `tq migrate agent` {#migrate-agent}

Agent の未適用分を反映します。`tq migrate agent up` と同じです。

**構文**

```text
tq migrate agent
```

**使用例**

```sh
tq migrate agent
```

## `tq migrate status` {#migrate-status}

Issue Tracker だけの適用状況を表示します。

**構文**

```text
tq migrate status
```

**使用例**

```sh
tq migrate status
```

## `tq migrate agent status` {#migrate-agent-status}

Agent だけの適用状況を表示します。

**構文**

```text
tq migrate agent status
```

**使用例**

```sh
tq migrate agent status
```

## `tq migrate down` {#migrate-down}

Issue Tracker の直近の1件を取り消します。先にデータベースをバックアップしてください。

**構文**

```text
tq migrate down
```

**使用例**

```sh
tq migrate down
```

## `tq migrate agent down` {#migrate-agent-down}

Agent の直近の1件を取り消します。先にデータベースをバックアップしてください。

**構文**

```text
tq migrate agent down
```

**使用例**

```sh
tq migrate agent down
```
