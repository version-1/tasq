---
id: overview
title: 概要
sidebar_position: 1
---

# 概念の概要

Tasq では、課題の管理、作業の実行、次の作業の計画を別々のサービスが担当します。[Software Factory](software-factory.md) では、これらのサービスが課題を通じて連携する仕組みを説明します。

- [Issue Tracker](issue-tracker.md) は課題、依存関係、コメントを管理します。
- [Orchestrator](orchestrator.md) は実行可能な課題を取得し、独立したワークツリーで作業を進めます。
- [Agent Service](agent-service.md) は単発・定期タスクで課題やコメントを確認し、次の作業を計画します。

![Tasq の構成図。左の Agent Service が tq CLI 経由で課題を確認・更新し、右の Orchestrator が Issue Tracker のキューから実行可能な課題を取得してワークツリーに割り当てます。](/img/tasq-architecture-ja.png)

## サービスごとに管理する情報

Issue Tracker はプロジェクト、課題、コメント、添付ファイルを管理します。課題の状態は、CLI、Web UI、Agent Service のどこから操作しても Issue Tracker に記録されます。

Orchestrator は課題の実行履歴、実行中のイベント、ワークツリーの情報を管理します。Agent Service はタスクの指示、実行予定、セッション、タスクの実行履歴を別に管理します。

## タスクの依存関係

大きな作業を小さな課題に分け、依存関係を指定すると、実行順序を決められます。Issue Tracker は依存関係を保存し、依存関係のグラフが正しいかどうかを検証します。

依存先が `done`、`cancelled`、`duplicate` のいずれかになった場合にのみ、その依存関係が解消します。`ready` の課題は、依存先がないか、すべての依存関係が解消すると `queued` に入り、実行対象になります。依存先が 1 件でも `review`、`blocked`、`failed` などの状態なら、後続の課題は `pending` のまま待機します。

## 課題を ready にしてから実行するまで

```mermaid
sequenceDiagram
  participant C as クライアント
  participant T as Issue Tracker
  participant O as Orchestrator
  C->>T: 課題を ready に変更
  O->>T: GET /api/v1/queue
  T-->>O: queued / pending
  Note over T,O: queued のみ実行対象
  O->>O: ワークツリーを準備
  O->>O: 実行とイベント記録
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
