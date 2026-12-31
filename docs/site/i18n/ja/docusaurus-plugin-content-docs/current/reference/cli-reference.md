---
id: cli-reference
title: CLI リファレンス
sidebar_label: 概要
---

# CLI リファレンス

操作したいコマンドを選ぶか、`tq --help` で一覧を表示します。初めて使う方は[インストール](../getting-started/install.md)と[エージェントチュートリアル](../getting-started/agent-tutorial.md)から始めてください。

## リソース別コマンド {#commands}

| コマンド | 用途 |
| --- | --- |
| <a id="課題コマンド"></a>[tq issue](cli/issue.md) | 起票、優先度、依存関係、状態遷移、レビュー |
| <a id="プロジェクトとワークフローのコマンド"></a>[tq project](cli/project.md) | リポジトリの登録、同期、実行設定 |
| <a id="コメントコマンド"></a>[tq comment](cli/comment.md) | 進捗、停止理由、引き継ぎの記録 |
| <a id="artifact-コマンド"></a>[tq artifact](cli/artifact.md) | PR、Markdown 文書、作業報告の関連付け |
| <a id="agent-tasks"></a>[tq agent](cli/agent.md) | タスクの予約と実行履歴の確認 |
| <a id="実行環境のコマンド"></a><a id="runtime-commands"></a>[tq service](cli/service.md) | 4サービスの一括管理 |
| [tq orchestrator](cli/orchestrator.md) | Orchestrator の個別操作 |
| [tq logs](cli/logs.md) | ログの表示と追跡 |
| [tq migrate](cli/migrate.md) | データベースの移行 |
| [tq config](cli/config.md) | 適用中の設定の確認 |
| [tq update](cli/update.md) | リリース版への更新 |
| [tq web / tui](cli/web.md) | ブラウザまたはターミナルでの表示 |
| <a id="api-直接実行コマンド"></a>[tq api](cli/api.md) | 許可された Issue Tracker API の呼び出し |
| [tq workflow](cli/workflow.md) | 旧形式のデータベースレコード専用 |
| [tq version](#version) | インストール済みのバージョンを確認 |

## 全体の形式 {#全体の形式}

```text
tq [--api-url URL] [--output text|json] <command> [arguments] [options]
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--api-url` | URL | 任意 | `TQ_API_URL` | Issue Tracker の接続先 |
| `--output` | enum | 任意 | `text` | `text` または `json` |

山括弧は必須の値、角括弧は省略可能な引数です。実行時は括弧ごと実際の値に置き換えます。例に含まれるシェル変数は事前に設定してください。

## キーと ID {#ids}

| 引数 | 例 | 確認方法 |
| --- | --- | --- |
| `<key>` | `tasq-todo` | `tq project list` → KEY |
| `<project-id>` | `1` | `tq project list` → ID |
| `<issue-id>` | `101` | `tq issue list --project tasq-todo` |
| `<document-id>` | `$DOC_ID` | `tq artifact document list 1` |
| `<task-id>` | `7` | `tq agent task list --project tasq-todo` |
| `<run-id>` | `10` | `tq agent task runs 7 --project tasq-todo` |

数値 ID は `#` を付けず正の整数で指定します。文書 ID は返された文字列をそのまま使います。`--project` にはキーを、文書コマンドには数値のプロジェクト ID を指定します。

## 環境変数とプロジェクトの選択 {#environment}

| 設定 | 解決順または既定値 |
| --- | --- |
| Issue Tracker | `--api-url` → `TQ_API_URL` → `$TQ_HOME/system/state.json` → `http://localhost:37651` |
| Agent | `--agent-url` → `TQ_AGENT_URL`（いずれか必須） |
| `TQ_HOME` | `~/.tasq`（正式版）、`~/.tasq-dev`（tqdev） |
| コメントの投稿者 | `--author` → `TQ_AUTHOR` → `author` → `USER` |

課題の作成・一覧、プロジェクトの状態確認・同期・再試行・設定では、明示したキー、管理ディレクトリ、Git の origin、`tq project use` の順に対象を決めます。origin が複数一致する場合はキーを指定します。正式版と開発版のホームは分けてください。

## 出力と終了コード {#output}

```sh
tq --output json issue list --project tasq-todo
```

一覧は JSON 配列で返ります。以下は一部の項目を抜粋した例です。

```json
[{"id":101,"projectKey":"tasq-todo","title":"Todo list","status":"ready","priority":"high"}]
```

スクリプトでは対応するコマンドに `--output json` を指定します。`issue watch` は NDJSON、`api` は生の応答を返します。`logs` と `tui` はテキスト専用です。`version`、`web`、更新の進捗はテキストで表示されます。[出力例](../guides/tq-output-stories.md)も参照してください。

| 終了コード | 意味 |
| --- | --- |
| `0` | 成功 |
| `1` | 処理、通信、API のエラー |
| `2` | 書式や引数の誤り |

## `tq version` {#version}

CLI のバージョンとビルド情報を表示します。

**構文**

```text
tq version
```

**使用例**

```sh
tq version
```
