# tasq

AI が扱いやすい、ローカルファーストの課題管理ツール。

Tasq は、`tq` CLI と Web UI を通じて、人間と AI エージェントが作業の目的、課題の状態、成果を共有するためのツールです。

[![Tasq の紹介動画を見る（日本語・1分51秒）](docs/site/static/img/tasq-intro-ja.png)](https://version-1.github.io/tasq/video/tasq-intro-ja.mp4)

English counterpart: [README.md](README.md).

## Tasq を使う理由

担当する人やエージェント、セッションが変わっても、作業の内容を理解できる必要があります。Tasq は、課題、優先度、依存関係、コメント、成果へのリンクを、人間と AI エージェントが使える一つのローカルな仕組みに集めることに注力します。

## 今後の方向性

Tasq は、AI が扱いやすいローカルファーストの課題管理ツールに開発の重点を移します。エージェントの実行やオーケストレーションは外部ツールに委ね、Tasq の中心的な責務としての拡張は行いません。

現在の配布物には引き続き orchestrator が含まれます。移行中のサポートは、セキュリティ、データの整合性、既存の作業手順に影響する回帰不具合の修正に限定し、新しいオーケストレーション機能の追加と Symphony 準拠の追加対応は停止します。この告知によって、既存のコマンド、保存済みデータ、実行時の動作は変わりません。

課題管理のみの運用を標準とする正式リリースの前に、単体運用の検証結果と既存 orchestrator の利用状況を確認し、任意機能としての維持、別リポジトリへの分離、提供終了のいずれとするかを公開します。削除時期は未定です。移行段階と互換性の方針は[ロードマップ](ROADMAP.ja.md)を参照してください。

課題とワークフロー、製品全体の説明は [Tasq ドキュメントサイト](https://version-1.github.io/tasq/ja/)を参照してください。

## Features

- エージェント向けサイズのタスク、優先度、依存関係、コメントを扱う課題キュー。
- タスク作成、状態更新、進捗コメント追加、ワークフローのスクリプト化に使う `tq` CLI。
- [開発版](docs/development.ja.md)の4サービス。Issue Tracker が課題、Orchestrator が課題の実行、Agent が定期タスクを管理し、Web が画面を提供します。
- プロジェクト、課題、コメント、キューの状態、サービスの状態を確認する Web UI。
- Git URL またはローカルリポジトリの `origin` を使ったプロジェクト登録。
- バイナリのみのローカル構成に必要な実行時バイナリを含むリリースアーカイブ。

## インストール

macOS または Linux で利用できます。動作環境と保存先の設定は[インストール](https://version-1.github.io/tasq/ja/getting-started/install)を参照してください。すでに Tasq をお使いの場合は、先に[更新手順](https://version-1.github.io/tasq/ja/guides/update-tasq)を確認してください。

```sh
curl -fsSLO https://raw.githubusercontent.com/version-1/tasq/main/scripts/install.sh
less install.sh
sh install.sh
export PATH="$HOME/.local/bin:$PATH"
tq version
```

インストーラーの内容を確認して実行したら、[ローカルサービスを起動して Web UI を開きます](https://version-1.github.io/tasq/ja/getting-started/install#services)。

## Tasq Tools をインストールする

CLI 操作・権限チェック・起票計画の3スキルは [Tasq Tools](plugins/tasq-tools/README.ja.md) でまとめてインストールできます。

以下は main 公開後の初回導入コマンドです。登録済みの場合は上記リンクの更新手順を参照してください。

**Codex**

```sh
codex plugin marketplace add https://github.com/version-1/tasq.git --ref main && codex plugin add tasq-tools@tasq
```

**Claude Code**

```sh
claude plugin marketplace add https://github.com/version-1/tasq.git && claude plugin install tasq-tools@tasq
```

## Codex に TQ Factory を導入する

Git と Codex CLI（0.179.0 で検証）を用意し、シェルで次の 1 行を実行します。公開リポジトリから取得し、マーケットプレイスへの登録とプラグインのインストール・有効化を行います。

```sh
codex plugin marketplace add https://github.com/version-1/tasq.git --ref main && codex plugin add tq-factory@tasq
```

必要な承認はクライアントで行ってください。導入後は CLI で新しいセッションを開始します。デスクトップアプリを使う場合は再起動してください。

起動中の課題トラッカーと登録済みのプロジェクトに `tq` で接続できることを確認し、「tq-factory で my-project の未完了課題を読み取り専用で整理して」と依頼します。`my-project` は自分のプロジェクトキーに置き換えてください。 [更新手順とトラブル対処](plugins/tq-factory/README.ja.md)

## Documentation

チュートリアル、ガイド、概念、リファレンスは、[Tasq ドキュメントサイト](https://version-1.github.io/tasq/ja/)を参照してください。

課題管理を中心に外部エージェントと連携する workflow package は、同梱の[TQ Factory plugin](plugins/tq-factory/README.ja.md)を参照してください。
