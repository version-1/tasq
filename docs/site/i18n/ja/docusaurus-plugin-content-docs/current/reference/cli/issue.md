---
id: issue
title: tq issue
---

# tq issue

課題の作成、実行待ちへの変更、レビューを行います。一連の流れは[エージェントチュートリアル](../../getting-started/agent-tutorial.md)で確認できます。

[共通オプションと引数](../cli-reference.md)を確認し、例のキーや ID は手元の値に置き換えてください。

## `tq issue list` {#issue-list}

選択したプロジェクトの課題一覧を表示します。対象が決まらない場合は全プロジェクトの課題を返します。

**構文**

```text
tq issue list [--project <key>]
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--project` | string | 任意 | [自動解決](../cli-reference.md#environment) | プロジェクトキー |

**使用例**

```sh
tq issue list --project tasq-todo
```

## `tq issue get` {#issue-get}

課題の詳細を表示します。JSON にはプロジェクトキー、状態、優先度が含まれます。

**構文**

```text
tq issue get <issue-id>
```

**使用例**

```sh
tq --output json issue get 101
```

JSON 出力の抜粋

```json
{"id":101,"projectKey":"tasq-todo","title":"Todo list","status":"ready","priority":"high"}
```

## `tq issue create` {#issue-create}

対象のプロジェクトに課題を作成します。自動解決できない場合は `--project` で指定します。

**構文**

```text
tq issue create [--project <key>] --title <title> [options]
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--title` | string | 必須 | — | 課題のタイトル |
| `--description` | string | 任意 | — | Markdown の説明 |
| `--status` | enum | 任意 | `backlog` | 課題の状態 |
| `--priority` | enum | 任意 | `normal` | 優先度 |
| `--assignee` | string | 任意 | — | 担当者 |
| `--dependency` | IDs | 任意 | — | 依存先の課題 ID をカンマ区切りで指定 |
| `--attach` | path | 任意 | — | PNG、JPEG、GIF、WebP |
| `--project` | string | 条件付き | [自動解決](../cli-reference.md#environment) | プロジェクトキー |

依存先には重複のない正の整数を指定します。`--attach` は Markdown に `attachment://` の参照を追記します。参照の書き込みに失敗するとアップロードした画像を削除します。

**使用例**

```sh
tq issue create --project tasq-todo --title "Todo list" --dependency 101,102 --priority high
```

| 状態 | 意味 |
| --- | --- |
| `backlog` | 未着手 |
| `ready` | 依存先の完了または割り当て待ち |
| `in_progress` | 実行中 |
| `review` | レビュー待ち |
| `done` | 完了 |
| `blocked` | 対応待ち |
| `failed` | 失敗 |
| `cancelled` | キャンセル済み |
| `duplicate` | 重複 |

優先度は低い順に `low`、`normal`（既定値）、`high`、`urgent` です。依存先が `done`、`cancelled`、`duplicate` のいずれかになると依存関係が解決します。`review` の間は後続の課題が待機します。

## `tq issue update` {#issue-update}

1項目以上を変更します。指定しない項目は現在の値を保ちます。

**構文**

```text
tq issue update <issue-id> [options]
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--title` | string | 任意 | — | 課題のタイトル |
| `--description` | string | 任意 | — | Markdown の説明 |
| `--status` | enum | 任意 | — | 課題の状態 |
| `--priority` | enum | 任意 | — | 優先度 |
| `--assignee` | string | 任意 | — | 担当者 |
| `--dependency` | IDs | 任意 | — | 依存先の課題 ID をカンマ区切りで指定 |
| `--attach` | path | 任意 | — | PNG、JPEG、GIF、WebP |
| `--clear-dependencies` | bool | 任意 | `false` | 依存関係をすべて解除 |

`--dependency` は依存先をすべて置き換えます。空の値は指定できません。すべて解除するには `--dependency` の代わりに `--clear-dependencies` を使います。

**使用例**

```sh
tq issue update "$ISSUE_ID" --dependency 101,102 --priority urgent
```

## 状態遷移 {#transitions}

| 操作 | 遷移元 | 遷移先 |
| --- | --- | --- |
| `start` | `ready`, `blocked` | `in_progress` |
| `submit-review` | `in_progress` | `review` |
| `approve` | `review` | `done` |
| `reopen` | `blocked`, `failed`, `cancelled`, `done`, `review` | `ready` |

上の操作は現在の状態を確認します。`ready`、`draft`、`close`、`cancel`、`update --status` は状態を直接指定します。

## `tq issue start` {#issue-start}

`ready` または `blocked` の課題を `in_progress` にします。Orchestrator に実行を依頼するには `ready` を使います。

**構文**

```text
tq issue start <issue-id>
```

**使用例**

```sh
tq issue start "$ISSUE_ID"
```

## `tq issue submit-review` {#issue-submit-review}

`in_progress` から `review` に移します。

**構文**

```text
tq issue submit-review <issue-id>
```

**使用例**

```sh
tq issue submit-review "$ISSUE_ID"
```

## `tq issue approve` {#issue-approve}

`review` から `done` に移します。GitHub の PR はマージされません。

**構文**

```text
tq issue approve <issue-id>
```

**使用例**

```sh
tq issue approve "$ISSUE_ID"
```

## `tq issue reopen` {#issue-reopen}

[遷移表](#transitions)の対象課題を `ready` に戻します。

**構文**

```text
tq issue reopen <issue-id>
```

**使用例**

```sh
tq issue reopen "$ISSUE_ID"
```

## `tq issue ready` {#issue-ready}

`ready` に変更し、依存関係の解決後に Orchestrator が実行できるようにします。

**構文**

```text
tq issue ready <issue-id>
```

**使用例**

```sh
tq issue ready "$ISSUE_ID"
```

## `tq issue draft` {#issue-draft}

課題を `backlog` に戻します。

**構文**

```text
tq issue draft <issue-id>
```

**使用例**

```sh
tq issue draft "$ISSUE_ID"
```

## `tq issue close` {#issue-close}

直接 `done` にします。レビューを経て完了する場合は `approve` を使います。

**構文**

```text
tq issue close <issue-id>
```

**使用例**

```sh
tq issue close "$ISSUE_ID"
```

## `tq issue cancel` {#issue-cancel}

`cancelled` にします。後続の課題が実行可能になる場合があります。

**構文**

```text
tq issue cancel <issue-id>
```

**使用例**

```sh
tq issue cancel "$ISSUE_ID"
```

## `tq issue report-failure` {#issue-report-failure}

操作 ID ごとに一度だけ失敗を報告します。再送時は同じ空でない ID を使います。

**構文**

```text
tq issue report-failure <issue-id> <operation-id> <reason>
```

**使用例**

```sh
tq issue report-failure "$ISSUE_ID" "$OPERATION_ID" "Build failed"
```

## `tq issue rename` {#issue-rename}

タイトルを変更します。

**構文**

```text
tq issue rename <issue-id> <title>
```

**使用例**

```sh
tq issue rename "$ISSUE_ID" "Add todo filtering"
```

## `tq issue edit` {#issue-edit}

説明を置き換えます。

**構文**

```text
tq issue edit <issue-id> <description>
```

**使用例**

```sh
tq issue edit "$ISSUE_ID" "Filter active and completed todos."
```

## `tq issue auto-merge` {#issue-auto-merge}

操作を省略すると、GitHub PR が登録された `review` の課題に [Auto Merge](../../guides/web-ui-operations.md#auto-merge) を依頼します。`--status` と `--stop` は併用できません。

**構文**

```text
tq issue auto-merge <issue-id> [--status | --stop] [--orchestrator-url URL]
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--status` | bool | 任意 | `false` | 状態だけを確認 |
| `--stop` | bool | 任意 | `false` | 監視を停止 |
| `--orchestrator-url` | URL | 任意 | ローカルの状態 | Orchestrator の接続先 |

**使用例**

```sh
tq issue auto-merge 101 --status
```

## `tq issue watch` {#issue-watch}

実行可能なキューを定期取得します。API の一時的なエラーは出力して監視を続けます。`--output` にかかわらず NDJSON を返します。

**構文**

```text
tq issue watch [--interval <seconds>] [--seen-ttl <seconds>] [--verbose]
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--interval` | int | 任意 | `30` | 取得間隔（秒、正の整数） |
| `--seen-ttl` | int | 任意 | `900` | 重複通知を抑える秒数。取得間隔より長く指定 |
| `--verbose` | bool | 任意 | `false` | 情報メッセージも表示 |

**使用例**

```sh
tq issue watch --interval 15 --seen-ttl 300 --verbose
```

出力例（課題の一部の項目を省略）

```text
{"type":"info","body":"polling started (interval=15s, seen-ttl=5m0s, source=queue.queued)"}
{"type":"event","eventType":"issue-ready","body":{"id":101,"status":"ready"}}
```
