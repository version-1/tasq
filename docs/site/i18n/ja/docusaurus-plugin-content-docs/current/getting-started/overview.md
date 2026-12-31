---
id: overview
title: 概要
slug: /
sidebar_position: 1
---

# 概要

Tasq は AI コーディングエージェントの作業をローカルで管理するツールです。Claude Code や Codex などに複数の課題を並行して任せ、作業の依頼からプルリクエストの作成までをひとつのカンバンで追えます。

すでに Tasq をお使いの場合は、インストール前に[更新手順](../guides/update-tasq.md)を確認してください。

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

## Software Factory {#software-factory}

<span id="architecture" />

Tasq では、[Software Factory](concepts/software-factory.md) という考え方で、課題を実装する流れと、結果を見て次の作業を決める流れをつなげます。

- **Inner Loop — 実装を進める。** Orchestrator が実行可能な課題を取得し、コーディングエージェントが独立した Git ワークツリーで実装、テスト、PR 作成を進めます。
- **Outer Loop — 次の作業を決める。** [Agent Service](concepts/agent-service.md) が指定したタイミングで課題やコメントを確認し、指示に応じて新たな課題を作成したり、依存関係を見直したりします。

<span id="agent-service" />

2つのループをつなぐのが Issue Tracker です。たとえば、結合テストで見つかった不具合をコメントに残すと、次の定期実行で Agent がその内容を読み、修正課題を提案できます。

![Tasq の構成図。左の Agent Service が tq CLI 経由で課題を確認・更新し、右の Orchestrator が Issue Tracker のキューから実行可能な課題を取得してワークツリーに割り当てます。](/img/tasq-architecture-ja.png)

## ユースケース {#use-cases}

| 用途 | 活用例 |
| --- | --- |
| 大規模な機能開発 | 検索機能をインデックス作成、API、画面の3つの課題に分けます。インデックス作成と画面の実装を並行して進め、3つの課題が完了したら結合テストを始めます。 |
| 自律的な開発 | エージェントに PR の作成を依頼します。`ok` の返答だけで進められる場合は Auto OK を使い、必要なチェックと承認がそろったら Auto Merge でマージします。 |
| 進捗の確認 | 毎朝、保留中の課題から、作業の再開に人の判断が必要なものをまとめます。 |
| 品質管理 | テスト結果のコメントを読み、検証が漏れたケースに対する回帰テストを提案します。 |
| 継続的な保守 | 依存パッケージの脆弱性チェック、重複コードの調査、ドキュメントの点検を定期的に依頼します。 |
| 継続的な改善 | 過去のレビューで繰り返し指摘された点を集め、チームのチェックリストに追加する項目を提案します。 |

[Agent Service の活用例](concepts/agent-service.md#scope)では、計画づくりや進捗の確認から、同じ課題を重複して起票せずに保守を続ける方法まで紹介します。

## 目的別ガイド {#documentation-map}

| やりたいこと | ドキュメント |
| --- | --- |
| CLI をインストールしてローカルサービスを起動する | [インストール](install.md) |
| 作業計画を課題に分け、GitHub で PR を作成する | [エージェントのチュートリアル](agent-tutorial.md) |
| リポジトリを登録・同期・移行する | [プロジェクトの管理](../guides/project-management.md) |
| エージェント用のスキルを導入する | [Tasq Tools のセットアップ](../guides/tasq-tools.md) |
| Codex にログインする | [Codex のセットアップ](../guides/codex-setup.md) |
| 書き込み範囲と実行権限を確認する | [Codex の権限設定](../guides/codex-permissions.md) |
| Tasq の構成を理解する | [基本概念](concepts/overview.md) |
| 作業手順をプロジェクトに合わせる | [ワークフローの設定](../guides/workflow-configuration.md) |
| 単発・定期タスクを設定する | [Agent タスク](../guides/agent-tasks.md) |
| コマンドの使い方を調べる | [CLI リファレンス](../reference/cli-reference.md) |
