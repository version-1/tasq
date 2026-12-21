---
id: cli-reference
title: CLI Reference
sidebar_position: 1
---

# CLI リファレンス

`tq` は、課題管理、プロジェクト設定、ワークフロー設定、API への直接アクセス、ローカルサービス、ログ、マイグレーション、Web UI、ターミナル UI を操作するコマンドラインインターフェースです。

## 全体の形式

```sh
tq [--api-url URL] [--output text|json] <resource> <action> [flags]
```

| フラグ | 説明 |
| --- | --- |
| `--api-url URL` | Issue Tracker API の URL。環境変数と状態ファイルによる検出を上書きします。 |
| `--output text\|json` | 出力形式。既定値は `text` です。 |

API URL は `--api-url`、`TQ_API_URL`、`$TQ_HOME/system/state.json`、`http://localhost:37651` の順で解決します。

## Agent のタスク {#agent-tasks}

Agent 管理 API のベース URL を `TQ_AGENT_URL` に設定します。操作名と ID の後に
`--agent-url URL` を指定すると、環境変数より優先されます。各コマンドは
Issue Tracker（`--api-url`）で `--project` のキーを ID に変換します。
これらは利用者向けの操作で、AI ツールの許可対象には含まれません。

```sh
tq agent task create --project demo --name Report --instruction - < report.txt
tq agent task list --project demo
tq agent task get 7 --project demo
tq agent task run 7 --project demo
tq agent task update 7 --project demo --repeat --cron-formula '0 9 * * *'
tq agent task cancel 7 10 --project demo
tq agent task reset-session 7 --project demo
tq agent task runs 7 --project demo
tq --output json agent task get-run 7 10 --project demo
tq agent task delete 7 --project demo
```

作成時の既定は、サービスの現在日時に始まる有効な単発タスクです。日時を指定するには
`--started-at 2026-12-21T09:00:00+09:00` を使います。`--instruction` に指示を直接渡すか、
`-` で標準入力から読み取ります。末尾の改行も保持します。

更新時に省略した項目は維持されます。`--enabled=false` で無効にし、`--enabled=true` で再開できます。
完了済みの単発タスクは、予定を変えずに手動で再実行できます。定期実行に切り替えるには、
`--repeat` とサービスの現地時刻に基づく数値形式の 5 項目の cron 式を指定します。
`--repeat=false` で式を解除できます。次回の予定は `get`、回答やエラーは `get-run` で確認します。
競合した場合は最新の状態を確認してから再試行してください。削除するとセッションと全実行履歴も消えます。

## 課題コマンド

| コマンド | 用途 |
| --- | --- |
| `tq issue list [--project <key>]` | `--project` を省略すると、全プロジェクトの課題を一覧表示します。 |
| `tq issue get <id>` | 1 件の課題を表示します。 |
| `tq issue create --project <key> --title <title>` | 指定したプロジェクトに課題を作成します。 |
| `tq issue update <id> [flags]` | 課題のフィールドを更新します。 |
| `tq issue watch [--interval <seconds>] [--seen-ttl <seconds>] [--verbose]` | 実行可能な課題を定期取得し、JSON イベントを出力します。 |
| `tq issue close <id>` | 課題を `done` に移動します。 |
| `tq issue cancel <id>` | 課題を `cancelled` に移動します。 |
| `tq issue ready <id>` | 課題を `ready` に移動します。 |
| `tq issue draft <id>` | 課題を `backlog` に移動します。 |
| `tq issue rename <id> <title>` | タイトルを更新します。 |
| `tq issue edit <id> <description>` | 説明を更新します。 |

`issue create` では `--project` と `--title` が必須です。`--description`、
`--status`、`--priority`、`--assignee`、`--dependency <comma-separated-ids>`、
`--attach` を指定でき、省略時のステータスと優先度はそれぞれ `backlog` と
`normal` です。`issue update` では、少なくとも 1 つの更新フラグが必要です。
同じ更新可能フィールドに加えて、依存関係を置き換える `--dependency` と、
削除する `--clear-dependencies` を指定できます。これらは同時に指定できず、
空の依存関係値は拒否されます。

`--attach` では PNG、JPEG、GIF、WebP の画像を指定でき、`attachment://` の
Markdown 参照を追記します。アップロード後に参照の更新が失敗した場合は、
CLI がアップロード済みの添付ファイルを削除します。

`tq issue watch` はエージェントのループ処理向けです。NDJSON のイベントエンベロープを出力し、実行待ちキューを読み、設定された TTL の間は同じ課題を重複して出力しません。一時的な API エラーが起きても取得を継続します。`--interval` の既定値は 30 秒で、正の値が必要です。`--seen-ttl` の既定値は 900 秒で、`--interval` より大きくなければなりません。グローバルな `--output` は使用しません。

## Artifact コマンド

| コマンド | 用途 |
| --- | --- |
| `tq artifact set <issue-id> --type pull_request <url>` | 課題のプルリクエスト URL を作成または置き換えます。 |
| `tq artifact delete <issue-id> --type pull_request` | 課題のプルリクエスト URL を削除します。 |
| `tq artifact document create <project-id> --type <type> --title <title> --file <path\|->` | プロジェクト所有の参照文書または作業レポートを保存します。 |
| `tq artifact document list <project-id>` | プロジェクト所有の文書メタデータを一覧表示します。 |
| `tq artifact document get <project-id> <document-id> [--raw]` | 文書を 1 件取得します。 |
| `tq artifact document update <project-id> <document-id> [--title <title>] [--file <path\|->]` | 文書のタイトルや本文を更新します。 |
| `tq artifact document delete <project-id> <document-id>` | 関連のない文書を削除します。 |
| `tq artifact document link <project-id> <document-id> <issue-id>` | 文書を課題に関連付けます。 |
| `tq artifact document unlink <project-id> <document-id> <issue-id>` | 課題との関連を解除します。 |

URL Artifact 用の `artifact set` と `artifact delete` は、正の課題 ID と `--type` を必要とし、グローバルな text / JSON 出力モードに対応します。

これらの URL Artifact コマンドで現在サポートする種別は `pull_request` だけです。URL はホストを含み userinfo を持たない絶対 `http` または `https` URL で、UTF-8 で 4,096 バイト以下でなければなりません。同じ課題と種別に対して `artifact set` を繰り返すと URL を置き換えます。

文書の種別は `reference_document` と `work_report` です。文書は pull request URL と別に保持し、プロジェクトが所有します。課題との関連がなくても作成できます。`link` では別プロジェクトの課題を含む複数の課題に 1 件の文書を関連付けられ、すべての課題から同じ本文を参照します。関連が残る文書は `delete` できないため、先に関連を解除します。`--file -` は標準入力から UTF-8 Markdown を読み込みます。ファイルと標準入力は 100,000 bytes 以下です。`list` は本文を返しません。通常の `get` はメタデータを含み、`get --raw` は末尾の改行を含む保存済み Markdown 本文をそのまま出力します。

## コメントコマンド

| コマンド | 用途 |
| --- | --- |
| `tq comment add <issue-id> --body <body>` | コメントを追加します。 |
| `tq comment list <issue-id>` | 課題のコメントを一覧表示します。 |

`comment add` には、`--type`（既定値は `general`。指定できる値は `progress`、`blocker`、`handoff`、`general`）、`--author`（`TQ_AUTHOR`、設定ファイルの `author`、`USER` の順に解決）、PNG、JPEG、GIF、WebP の画像を指定する `--attach` があります。

## プロジェクトとワークフローのコマンド

| コマンド | 用途 |
| --- | --- |
| `tq project add [--key KEY] [path]` | ローカルディレクトリを登録します。パスの既定値は `.` です。 |
| `tq project check [KEY]` | 登録先の `WORKFLOW.md` を検証します。 |
| `tq project list` | 登録済みのプロジェクトを一覧表示します。 |
| `tq project remove [-y] KEY` | プロジェクトを削除します。確認時にキーを入力します。`-y` で確認を省略できます。 |
| `tq workflow add --project <key> (--file <path> \| --body <text>)` | ワークフローの上書きを保存します。 |
| `tq workflow remove --project <key>` | 保存済みの上書きを削除します。 |
| `tq workflow show --project <key> [--json]` | 解決済みワークフローを表示します。 |

v0.5.0 で、未登録のローカルディレクトリを開き、次のコマンドを実行します。

```sh
tq project add --key my-app .
tq project check my-app
tq project list
```

`add` は現在のディレクトリを `my-app` として登録します。`--key` を省略すると、ディレクトリ名からキーを生成します。`WORKFLOW.md` がなければ作成し、必要に応じて `.gitignore` に `.worktrees` を追加します。

`check` は `WORKFLOW.md` の有無、フロントマター、`tq` の使い方を検証し、項目ごとに結果を表示します。登録したディレクトリで実行する場合はキーを省略できます。`list` の一覧に `my-app` が表示されます。

`workflow show` は、登録済みプロジェクトの `WORKFLOW.md`、保存済みプロジェクト上書き、`$TQ_HOME/WORKFLOW.md` の順に解決します。

### プロジェクトの削除

**削除前に確認してください。** `tq project remove KEY` はプロジェクトと、その配下の課題、課題間の依存関係、コメント、添付ファイルの記録と Issue Tracker のホーム配下にある添付ファイル本体、保存済みのワークフロー上書き設定を完全に削除します。登録先のディレクトリと Git の作業ツリーは変更しません。

確認時にプロジェクトキーを正確に入力してください。一致しない場合は削除を中止します。`-y` で省略できるのは入力確認だけです。[API が削除を拒否する条件](./api.md#project-deletion)は変わりません。

<a id="実行環境のコマンド"></a>

## 実行環境のコマンド {#runtime-commands}

| コマンド | 用途 |
| --- | --- |
| `tq service start` | issue-tracker と Web UI を起動します。 |
| `tq service stop` | local services を停止します。 |
| `tq service status` | service status を表示します。 |
| `tq orchestrator start` | ローカル orchestrator だけを起動します。起動中のローカル Issue Tracker が必要です。 |
| `tq orchestrator stop` | ローカル orchestrator だけを graceful に停止します。 |
| `tq orchestrator status` | ローカル orchestrator の status を表示します。 |
| `tq logs <service> [-n <lines>] [-f]` | service logs を読みます。 |
| `tq migrate` | issue-tracker migrations を適用します。 |
| `tq migrate orchestrator` | orchestrator migrations を適用します。 |
| `tq migrate agent [down\|status]` | Agent DB のみを対象に、移行の適用、直近 1 件の取り消し、状態確認を行います。 |
| `tq migrate down` | migrations を rollback します。 |
| `tq migrate status` | migration status を表示します。 |
| `tq web` | 実行中の Web UI を開きます。 |
| `tq tui` | 実験的な読み取り専用ターミナル UI を開きます。別名は `tq console` と `tq c` です。 |
| `tq config` | ビルド、ホームディレクトリ、解決済み設定を表示します。 |
| `tq version` | バージョン情報を出力します。 |
| `tq update [-y] [--tag <tag>]` | リリースをインストールし、Issue Tracker のマイグレーションを適用して、Issue Tracker と Web だけを起動します。 |

ログ対象には `tracker` または `issue-tracker`、`orchestrator`、`web` を指定できます。

`service start` はプロセスを起動する前に Issue Tracker の未適用マイグレーションを確認し、必要な場合は `tq migrate` を案内します。既定ではポート 37651 と 37653 を使います。いずれかが使用中の場合は loopback ポートを提案し、`-y` がない限り確認を求めます。`service stop` は Web、orchestrator、Issue Tracker の順に停止します。`service status` はサービスの状態、PID、ポート、稼働時間を表示し、JSON 出力にも対応します。

`logs` は `$TQ_HOME/system/log/` 以下のファイルを読み、`-n` と `-f` を使えますが JSON 出力には対応しません。`web` はサービス状態から URL を開き、Web UI が起動していない場合は失敗します。

`tq tui [--orchestrator-url URL]` はターミナルを必要とし、テキスト出力だけに対応します。課題、コメント、Artifact、利用可能な実行状態を読み取りますが、データを変更するリクエストは送信しません。ローカル state が接続先 Issue Tracker に属する場合だけ orchestrator を検出します。意図的な remote pairing には `--orchestrator-url` を指定します。

`tq config` は、バージョン、ビルドプロファイル、`TQ_HOME` の上書き、解決済みホームディレクトリ、設定ファイルのパス、解決済みの値を表示します。YAML の生データは表示しません。スクリプトではグローバルオプションの `--output json` を使用します。

`tq update` は現在のバージョンと更新先のバージョンを表示し、サービスを停止する前に確認を求めます。既定では最新の正式リリースをインストールし、`tq version` でバージョンを検証します。`-y` は確認を省略します。`--tag` でリリースまたはプレリリースのタグを指定できます。

更新後も orchestrator は停止したままです。エージェントの実行を再開するには、`tq migrate orchestrator` で未適用のマイグレーションを適用してから、`tq orchestrator start` で orchestrator を起動してください。

`dev` など空でないビルドプロファイルを持つバイナリでは、汎用のリリース成果物がそのプロファイルを保持しないため、`tq update` を使用できません。

具体的な手順とサービス停止時の注意事項は、[Tasq を更新する](../guides/update-tasq.md)を参照してください。

## API 直接実行コマンド

型付きコマンドがない Issue Tracker 操作には `tq api` を使用します。

```sh
tq api GET /api/v1/issues --query states=ready
tq api POST /api/v1/issues --header 'X-Request-ID: local-123' --data @request.json
```

```text
tq api <method> <path> [--query key=value] [--header 'Name: value'] [--data value|@file|-]
```

パスには許可リストに含まれる、エンコードされていない絶対 `/api/v1/...` パスを指定します。完全な URL、フラグメント、ドットセグメント、空セグメント、末尾のスラッシュは拒否されます。`--query` と `--header` は繰り返し指定できます。`--data` にはリテラル値、`@file`、または標準入力を表す `-` を指定でき、`POST`、`PUT`、`PATCH` でだけ使用できます。

書き込みや削除の前に確認プロンプトは表示されず、リダイレクトにも追従しません。タイムアウトは 10 秒です。レスポンスのバイト列をそのまま出力するため、グローバルな `--output` は変換に使われません。終了コードは HTTP `2xx` で `0`、HTTP または通信エラーで `1`、使い方、入力、許可リストの検証エラーで `2` です。
