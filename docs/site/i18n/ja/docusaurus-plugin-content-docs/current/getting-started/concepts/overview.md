---
id: overview
title: 概要
sidebar_position: 1
---

# 概念の概要

Tasq はタスク状態、エージェント実行状態、ワークスペース metadata を分離し、
複数の AI コーディングエージェントのタスクを、1 つの mutable checkout を共有させずに
並列実行できるようにします。

issue-tracker はユーザーとエージェントが取り組んでいる対象を所有します。orchestrator
は agent runs、workspaces、runtime events の記録方法を所有します。`tq` CLI と Web UI
はこれらのサービスの上にあり、人間とエージェントが同じローカルの source of truth を
使えるようにします。

![Tasq の概念概要](/img/concepts-overview-ja.svg)

## 所有モデル

issue-tracker は projects、issues、comments、attachments、board summaries の
user-facing source of truth です。`tq`、エージェント向け CLI guide、Web UI などの
clients は issue-tracker API を通じてその状態を読み書きします。

orchestrator は runs、runner events、workspace metadata の runtime source of truth です。
実行可能なタスクのために isolated workspace を準備し、何が起きたかを確認できる
runtime state を記録します。issue status を直接変更しません。task status が変わる
場合でも、その変更は issue-tracker を通ります。

## タスクの依存関係

大きな作業を小さな課題に分け、依存関係を指定すると、実行順序を決められます。Issue Tracker は依存関係を保存し、依存関係のグラフが正しいかどうかを検証します。

依存先が `done`、`cancelled`、`duplicate` のいずれかになった場合にのみ、その依存関係が解消します。`ready` の課題は、依存先がないか、すべての依存関係が解消すると `queued` に入り、実行対象になります。依存先が 1 件でも `review`、`blocked`、`failed` などの状態なら、後続の課題は `pending` のまま待機します。

## クライアントの流れ

```mermaid
flowchart LR
  CLI[tq CLI] --> Tracker[Issue Tracker API]
  Web[Web UI] --> Tracker
  Tracker --> IssueDB[(issues.sqlite)]
  Tracker --> Attachments[$TQ_HOME attachments]
  Tracker -. ready tasks .-> Orchestrator[Orchestrator API]
  Orchestrator[Orchestrator API] --> RunDB[(orchestrator.sqlite)]
  Orchestrator --> Workspaces[Isolated workspaces]
  Workspaces --> Agents[AI coding agents]
  Web -. runtime views .-> Orchestrator
```

## 状態の境界

Issue status と run status は意図的に異なる概念であり、それぞれ単一の owner を持ちます。
issue-tracker が issue status を、orchestrator が run status と workspace metadata を所有します。

この分離により、orchestration internals が進化しても user workflow は安定したままに
なります。また、issue workflow state を変えずに、Web UI に表示される run metadata
から blocked になった Codex セッションを復旧できます。

status の正典となる値の一覧、queue-status の導出、標準遷移は
[Issue and Queue Status](https://github.com/version-1/tasq/blob/main/docs/design/status.ja.md) を、
所有関係の要約は
[Architecture: State Ownership](https://github.com/version-1/tasq/blob/main/docs/design/architecture.ja.md#state-ownership)
を参照してください。
