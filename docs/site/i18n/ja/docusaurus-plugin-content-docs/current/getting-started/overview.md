---
id: overview
title: 概要
slug: /
sidebar_position: 1
---

# 概要

[Agent](../guides/agent-tasks.md) では、複数のプロジェクトでタスクを単発または定期的に実行できます。専用画面で予定を設定し、実行履歴を確認できます。旧版をご利用の方は、インストール前に[更新手順](../guides/update-tasq.md)を確認してください。

Tasq は、Claude Code、Codex などの AI coding agent で複数の実装タスクを並列実行するための task manager です。

タスクごとに独立した workspace を作成し、task registration、agent execution、state management、review、integration までの workflow を支援します。

<video src="/tasq/video/tasq-intro-ja.mp4" poster="/tasq/img/tasq-intro-ja.png" controls playsInline preload="metadata" width="100%">
  <a href="/tasq/video/tasq-intro-ja.mp4">Tasq の紹介動画を見る。</a>
</video>

## 並列開発で起きる課題 {#problem}

複数の AI エージェントに実装を任せると、コードを書くよりも、進捗の確認や作業の調整に時間がかかることがあります。

- **進捗を追いにくい。** ターミナルを行き来して、誰が何を進めているか、どこで作業が止まっているか、次に何をレビューすべきかを確認します。
- **作業の順番を人が調整する。** たとえば、新しい API を使う画面を作るには、API の変更が取り込まれたことを確認してから、画面の実装を依頼します。
- **作業環境の準備を繰り返す。** 同じ作業ディレクトリを共有すると、変更が衝突するおそれがあります。環境を分けると、今度は課題ごとに初期設定が必要です。
- **人の対応が必要になる。** 質問への返答が遅れると、エージェントは次の作業に進めません。実装後も、プルリクエスト（PR）の作成、チェック結果の確認、マージが残ります。

## Tasq での解決方法 {#solution}

Tasq では、エージェントへの作業依頼からマージまでを課題ごとに管理できます。

- **カンバンで進捗を把握する。** 課題の状態が変わると、ボードも自動で更新されます。作業中、対応待ち、レビュー待ちの課題を一覧できます。
- **依存関係で実行順を決める。** 画面の課題に API の課題を依存先として登録します。両方が `ready` でも、依存関係が解消するまで画面の実装は始まりません。互いに依存しない課題は並列に実行できます。
- **環境の準備を自動化する。** Tasq は課題ごとに独立した Git ワークツリーを用意します。`after_create` フックを設定すると、作成時に依存パッケージをインストールできます。
- **自動化する範囲を選ぶ。** PR の作成はエージェントに任せられます。`ok` と返せば進められる対応待ちの課題には、[Auto OK](../guides/recover-blocked-session.md) で自動返信できます。レビュー中の PR で [Auto Merge](../guides/web-ui-operations.md#auto-merge) を有効にすると、必要なチェックと承認がそろい次第、エージェントがマージします。

### Tasq の構成と Agent の役割 {#architecture}

`tq` CLI または Web UI で課題と依存関係を登録します。Orchestrator は `GET /api/v1/queue` で Issue Tracker に定期的に問い合わせ、実行可能な課題をそれぞれ独立した Git ワークツリーで進めます。

<span id="agent-service" />

[Agent](../guides/agent-tasks.md) は単発または定期タスクで、`tq` CLI を通じて担当プロジェクトの課題を確認・更新します。たとえば、画面の実装に API の完成が必要だと判断したら、画面の課題に API の課題を依存先として追加できます。すると、画面の課題が `ready` でも、依存関係が解消するまで Issue Tracker が実行を保留します。

![Tasq の構成図。左の Agent Service が tq CLI 経由で課題を確認・更新し、右の Orchestrator が Issue Tracker のキューから実行可能な課題を取得してワークツリーに割り当てます。](/img/tasq-architecture-ja.png)

## Tasq が提供するもの

- 実装作業の task management。
- Agent execution のための isolated Git worktrees。
- 1 つの mutable checkout を共有しない parallel agent execution。
- Running work から reviewed output までの review workflow support。
- `requestApproval` 待ちなどで Codex の実行が blocked になっても、Codex CLI から
  `codex resume <session-id>` を使って作業を続行できる復旧経路。詳しくは
  [blocked になったセッションを復旧する](../guides/recover-blocked-session.md)を参照してください。
- Local issue tracker、`tq` CLI、Web UI、run history と workspace metadata のための orchestration boundary。

## Goal

Tasq は code generation を速くするためだけのものではありません。parallel AI-agent work によって増える management cost を下げるための tool です。

Task management、workspace isolation、agent execution を 1 つの workflow として扱えるようにします。

## Documentation Map

| ドキュメント | 使う場面 |
| --- | --- |
| [インストール](install.md) | CLI をインストールし、ローカルサービスを起動する場合。 |
| [Agent Tutorial](agent-tutorial.md) | エージェントが作成した計画を Tasq の課題にし、GitHub pull request まで進めたい場合。 |
| [Setup Guide](setup-guide.md) | 繰り返すエージェント作業に向けて、Codex とローカルコマンドの権限を準備する場合。 |
| [Concepts](concepts/overview.md) | アーキテクチャを理解したい場合。 |
| [Guides](../guides/workflow-configuration.md) | 一般的な操作の手順が必要な場合。 |
| [Reference](../reference/cli-reference.md) | コマンド、API、設定、スキーマの詳細を確認したい場合。 |
