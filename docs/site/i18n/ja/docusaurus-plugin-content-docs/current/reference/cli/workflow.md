---
id: workflow
title: tq workflow（旧形式）
---

# tq workflow（旧形式）

旧形式のデータベースレコードを扱います。管理対象のプロジェクトでは [tq project settings](project.md#project-settings) で適用中の設定を確認・変更してください。[ワークフローの設定](../../guides/workflow-configuration.md)も参照してください。

[共通オプションと引数](../cli-reference.md)を確認し、例のキーや ID は手元の値に置き換えてください。

## `tq workflow show` {#workflow-show}

保存済みのワークフローだけを表示します。データベースにレコードがなければ失敗します。

**構文**

```text
tq workflow show --project <key> [--json]
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--project` | string | 必須 | — | 旧形式のプロジェクトキー |
| `--json` | bool | 任意 | `false` | JSON で表示。`--output json` でも指定可能 |

**使用例**

```sh
tq workflow show --project legacy --json
```

## `tq workflow add` {#workflow-add}

上書き設定を保存または置換します。入力方法はどちらか一方です。いずれも `---` の行で囲んだ YAML オブジェクト形式のフロントマターと、その後の本文が必要です。

**構文**

```text
tq workflow add --project <key> (--file <path> | --body <text>)
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--project` | string | 必須 | — | 旧形式のプロジェクトキー |
| `--file` | path | 条件付き | — | ファイルから読み込む |
| `--body` | string | 条件付き | — | 全文を直接指定 |

**使用例**

```sh
tq workflow add --project "$PROJECT_KEY" --file workflow.md
```

## `tq workflow remove` {#workflow-remove}

保存した旧形式の上書き設定を削除します。

**構文**

```text
tq workflow remove --project <key>
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--project` | string | 必須 | — | 旧形式のプロジェクトキー |

**使用例**

```sh
tq workflow remove --project "$PROJECT_KEY"
```
