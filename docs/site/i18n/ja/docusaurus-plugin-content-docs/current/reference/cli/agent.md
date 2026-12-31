---
id: agent
title: tq agent
---

# tq agent

利用者が単発・定期タスクを管理します。これらの操作は AI ツールの許可対象外です。準備、競合時の対応、復旧は [Agent タスク](../../guides/agent-tasks.md)を参照してください。

[共通オプションと引数](../cli-reference.md)を確認し、例のキーや ID は手元の値に置き換えてください。

## 接続先と ID {#connection}

`tq service status` で Agent のポートを確認し、実際の値に置き換えます。以下の例は環境変数を使います。プロジェクトキーは共通の `--api-url` 設定に従って Issue Tracker で解決します。

```sh
export TQ_AGENT_URL=http://127.0.0.1:37654
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--project` | string | 必須 | — | すべての操作でプロジェクトキーを指定 |
| `--agent-url` | URL | 条件付き | `TQ_AGENT_URL` | 環境変数が未設定なら必須。操作名と ID の後に指定 |

`list` で `TASK_ID`、`runs` で `RUN_ID` を調べ、対象の数値 ID を変数に設定してから実行します。競合時は最新の状態を再取得してください。

## `tq agent task list` {#agent-task-list}

タスクと ID を一覧表示します。

**構文**

```text
tq agent task list --project <key> [--agent-url URL]
```

**使用例**

```sh
tq agent task list --project tasq-todo
```

## `tq agent task create` {#agent-task-create}

CLI の既定では、すぐに実行可能な単発タスクを有効な状態で作ります。例では無効にして登録します。

**構文**

```text
tq agent task create --project <key> [--agent-url URL] --name <name> --instruction <text|-> [options]
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--name` | string | 必須 | — | 空でないタスク名 |
| `--instruction` | string | 必須 | — | 指示文。`-` は末尾の改行を含む標準入力 |
| `--enabled` | bool | 任意 | `true` | `--enabled=false` で無効化 |
| `--started-at` | RFC3339 | 任意 | サービスの現在時刻 | タイムゾーン付き開始日時 |
| `--repeat` | bool | 任意 | `false` | 繰り返し実行を有効化 |
| `--cron-formula` | string | 条件付き | — | 繰り返し時のみ必須。サービスの現地時刻で数値の cron 式を5項目指定 |

**使用例**

```sh
tq agent task create --project tasq-todo --name Report --instruction 'List open issues' --enabled=false
```

## `tq agent task get` {#agent-task-get}

保存した指示、状態、次回の実行予定を確認します。

**構文**

```text
tq agent task get <task-id> --project <key> [--agent-url URL]
```

**使用例**

```sh
tq agent task get "$TASK_ID" --project tasq-todo
```

## `tq agent task update` {#agent-task-update}

1項目以上を指定し、その項目だけを変更します。繰り返しを解除するときは `--cron-formula` を渡さず `--repeat=false` を指定します。保存済みの cron 式も削除されます。

**構文**

```text
tq agent task update <task-id> --project <key> [--agent-url URL] [options]
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--name` | string | 任意 | 変更なし | 空でないタスク名 |
| `--instruction` | string | 任意 | 変更なし | 指示文。`-` は末尾の改行を含む標準入力 |
| `--enabled` | bool | 任意 | 変更なし | `--enabled=false` で無効化 |
| `--started-at` | RFC3339 | 任意 | 変更なし | タイムゾーン付き開始日時 |
| `--repeat` | bool | 任意 | 変更なし | 繰り返し実行を有効化 |
| `--cron-formula` | string | 任意 | 変更なし | 繰り返し時のみ必須。サービスの現地時刻で数値の cron 式を5項目指定 |

**使用例**

```sh
tq agent task update "$TASK_ID" --project tasq-todo --repeat --cron-formula '0 9 * * *' --enabled=false
```

## `tq agent task run` {#agent-task-run}

手動実行を依頼します。完了した単発タスクも予定を変更せず再実行できます。

**構文**

```text
tq agent task run <task-id> --project <key> [--agent-url URL]
```

**使用例**

```sh
tq agent task run "$TASK_ID" --project tasq-todo
```

## `tq agent task runs` {#agent-task-runs}

タスクの実行履歴を一覧表示します。

**構文**

```text
tq agent task runs <task-id> --project <key> [--agent-url URL]
```

**使用例**

```sh
tq agent task runs "$TASK_ID" --project tasq-todo
```

## `tq agent task get-run` {#agent-task-get-run}

指定した実行の指示、結果、エラーを取得します。

**構文**

```text
tq agent task get-run <task-id> <run-id> --project <key> [--agent-url URL]
```

**使用例**

```sh
tq --output json agent task get-run "$TASK_ID" "$RUN_ID" --project tasq-todo
```

## `tq agent task cancel` {#agent-task-cancel}

待機中または実行中の処理を1件キャンセルします。両方の ID を確認してください。

**構文**

```text
tq agent task cancel <task-id> <run-id> --project <key> [--agent-url URL]
```

**使用例**

```sh
tq agent task cancel "$TASK_ID" "$RUN_ID" --project tasq-todo
```

## `tq agent task reset-session` {#agent-task-reset-session}

実行終了後に会話をリセットします。次回は新しい会話で開始し、過去の回答は履歴に残ります。

**構文**

```text
tq agent task reset-session <task-id> --project <key> [--agent-url URL]
```

**使用例**

```sh
tq agent task reset-session "$TASK_ID" --project tasq-todo
```

## `tq agent task delete` {#agent-task-delete}

**タスクとセッション、全実行履歴を完全に削除します。** 先に `get` で対象を確認してください。

**構文**

```text
tq agent task delete <task-id> --project <key> [--agent-url URL]
```

**使用例**

```sh
tq agent task delete "$TASK_ID" --project tasq-todo
```
