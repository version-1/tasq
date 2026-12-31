---
id: project
title: tq project
---

# tq project

リポジトリと実行設定を管理します。移行と復旧の手順は[プロジェクトの管理](../../guides/project-management.md)を参照してください。

[共通オプションと引数](../cli-reference.md)を確認し、例のキーや ID は手元の値に置き換えてください。

## `tq project list` {#project-list}

プロジェクトの数値 ID、キー、状態、リモートを一覧表示します。

**構文**

```text
tq project list [--all]
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--all` | bool | 任意 | `false` | アーカイブ済みも表示 |

**使用例**

```sh
tq project list --all
```

## `tq project add` {#project-add}

SSH または HTTPS の URL を登録します。ディレクトリを渡すと Git の origin を読み取ります（既定は `.`）。元の作業場所を変更せず、別のリポジトリを非同期で準備します。

**構文**

```text
tq project add [URL or path] [--slug <key>] [--base <branch>]
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--slug` | string | 任意 | リポジトリ名 | 登録後に変更できない一意のキー |
| `--base` | string | 任意 | リモートの既定値 | ベースブランチ |

同じ URL を再登録すると警告が出ます。異なるキーを指定してください。

**使用例**

```sh
tq project add . --slug tasq-todo --base main
```

## `tq project use` {#project-use}

現在のホームに既定のプロジェクトを保存します。明示したキー、管理ディレクトリ、一致する origin が優先されます。

**構文**

```text
tq project use (<key> | --project <key>)
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--project` | string | 条件付き | — | キーをフラグまたは位置引数の一方で指定 |

**使用例**

```sh
tq project use tasq-todo
```

## `tq project status` {#project-status}

状態、処理内容、失敗理由を表示します。`pending` や `cloning` から `ready` に変わるまで待ちます。アーカイブ済みはキーを指定します。

**構文**

```text
tq project status [<key> | --project <key>]
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--project` | string | 任意 | [自動解決](../cli-reference.md#environment) | 位置引数の代わりにキーを指定 |

**使用例**

```sh
tq project status tasq-todo
```

## `tq project sync` {#project-sync}

最新の参照を取得します。既存のワークツリーはリベースしません。

**構文**

```text
tq project sync [<key> | --project <key>]
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--project` | string | 任意 | [自動解決](../cli-reference.md#environment) | 位置引数の代わりにキーを指定 |

**使用例**

```sh
tq project sync tasq-todo
```

## `tq project retry` {#project-retry}

原因を解消してから、失敗した準備処理を再試行します。

**構文**

```text
tq project retry [<key> | --project <key>]
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--project` | string | 任意 | [自動解決](../cli-reference.md#environment) | 位置引数の代わりにキーを指定 |

**使用例**

```sh
tq project retry tasq-todo
```

## `tq project check` {#project-check}

管理対象のプロジェクトの状態、または旧形式のワークフローファイルを確認します。

**構文**

```text
tq project check [<key>]
```

**使用例**

```sh
tq project check tasq-todo
```

## `tq project settings` {#project-settings}

個別設定と適用結果を表示します。JSON オブジェクトを渡すと設定を変更し、`null` で継承に戻します。[ワークフローの設定](../../guides/workflow-configuration.md)も参照してください。

**構文**

```text
tq project settings [--global | --project <key> | <key>] [--patch <json>]
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--project` | string | 任意 | [自動解決](../cli-reference.md#environment) | 位置引数の代わりにキーを指定 |
| `--global` | bool | 任意 | `false` | 全体設定。プロジェクトと同時に指定不可 |
| `--patch` | JSON | 任意 | — | 指定した項目を変更 |

**使用例**

```sh
tq project settings --project tasq-todo
```

プロジェクトの同時実行数を変更する例

```sh
tq project settings --project tasq-todo --patch '{"max_concurrent_agents":2}'
```

## `tq project migrate` {#project-migrate}

旧形式のプロジェクトを移行します。ID、課題、コメント、履歴を維持し、対応するワークフロー設定をデータベースから取り込みます。個別設定を優先し、移行済みのプロジェクトは除外します。

**構文**

```text
tq project migrate [--dry-run] [--project <key>]
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--dry-run` | bool | 任意 | `false` | 移行内容と警告のみ表示 |
| `--project` | string | 任意 | 旧形式の全プロジェクト | 1件に限定 |

先に旧ワーカーを停止します。未プッシュの変更やワークツリーは転送されません。事前確認では fetch せずローカルの origin 追跡参照を使います。

**使用例**

```sh
tq project migrate --dry-run --project legacy
```

## `tq project remove` {#project-remove}

管理対象のプロジェクトをアーカイブします。**旧形式の場合はデータが削除されます。** 管理対象の場合はキーを入力して確定します。

**構文**

```text
tq project remove [-y] <key>
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `-y` | bool | 任意 | `false` | 確認を省略 |

**使用例**

```sh
tq project remove "$PROJECT_KEY"
```

## `tq project restore` {#project-restore}

アーカイブしたプロジェクトを再度準備します。進捗は `tq project status` で確認します。

**構文**

```text
tq project restore (<key> | --project <key>)
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--project` | string | 条件付き | — | キーをフラグまたは位置引数の一方で指定 |

**使用例**

```sh
tq project restore "$PROJECT_KEY"
```

## `tq project purge` {#project-purge}

アーカイブ済みの**ローカルデータと履歴を完全に削除**します。未コミットや未プッシュの変更があると削除は保留されます。リモートは変更しません。

**構文**

```text
tq project purge [-y] (<key> | --project <key>)
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--project` | string | 条件付き | — | キーをフラグまたは位置引数の一方で指定 |
| `-y` | bool | 任意 | `false` | 確認を省略 |

**使用例**

```sh
tq project purge "$PROJECT_KEY"
```
