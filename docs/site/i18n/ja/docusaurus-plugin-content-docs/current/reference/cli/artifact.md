---
id: artifact
title: tq artifact
---

# tq artifact

PR の URL は課題に属します。Markdown 文書はプロジェクトに属し、別プロジェクトを含む複数の課題から同じ本文を参照できます。

[共通オプションと引数](../cli-reference.md)を確認し、例のキーや ID は手元の値に置き換えてください。

## `tq artifact set` {#artifact-set}

PR リンクを登録または置換します。ホストを含みユーザー情報を含まない HTTP(S) の絶対 URL を指定します。UTF-8 で最大 4,096 バイトです。

**構文**

```text
tq artifact set <issue-id> --type pull_request <url>
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--type` | enum | 必須 | — | `pull_request` |

**使用例**

```sh
tq artifact set "$ISSUE_ID" --type pull_request "$PR_URL"
```

## `tq artifact delete` {#artifact-delete}

課題からリンクを削除します。GitHub の PR は残ります。

**構文**

```text
tq artifact delete <issue-id> --type pull_request
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--type` | enum | 必須 | — | `pull_request` |

**使用例**

```sh
tq artifact delete "$ISSUE_ID" --type pull_request
```

## `tq artifact document create` {#artifact-document-create}

課題に紐付けずに文書を保存できます。数値のプロジェクト ID は `tq project list` で確認します。

**構文**

```text
tq artifact document create <project-id> --type <type> --title <title> --file <path|->
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--type` | enum | 必須 | — | `reference_document` または `work_report` |
| `--title` | string | 必須 | — | 文書のタイトル |
| `--file` | path | 必須 | — | UTF-8 の Markdown。最大 100,000 バイト。`-` で標準入力 |

**使用例**

```sh
tq artifact document create "$PROJECT_ID" --type work_report --title "Test results" --file report.md
```

## `tq artifact document list` {#artifact-document-list}

本文を除く文書情報と ID を一覧表示します。

**構文**

```text
tq artifact document list <project-id>
```

**使用例**

```sh
tq artifact document list 1
```

## `tq artifact document get` {#artifact-document-get}

文書情報と本文を取得します。

**構文**

```text
tq artifact document get <project-id> <document-id> [--raw]
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--raw` | bool | 任意 | `false` | JSON 指定時も末尾の改行を含めて Markdown 本文のみ出力 |

**使用例**

```sh
tq artifact document get 1 "$DOC_ID" --raw
```

## `tq artifact document update` {#artifact-document-update}

1項目以上を指定します。変更は紐付けたすべての課題に反映されます。

**構文**

```text
tq artifact document update <project-id> <document-id> [--title <title>] [--file <path|->]
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--title` | string | 任意 | — | 文書のタイトル |
| `--file` | path | 任意 | — | UTF-8 の Markdown。最大 100,000 バイト。`-` で標準入力 |

**使用例**

```sh
tq artifact document update "$PROJECT_ID" "$DOC_ID" --file report.md
```

## `tq artifact document link` {#artifact-document-link}

文書の所有プロジェクト ID を指定して課題に紐付けます。

**構文**

```text
tq artifact document link <project-id> <document-id> <issue-id>
```

**使用例**

```sh
tq artifact document link "$PROJECT_ID" "$DOC_ID" "$ISSUE_ID"
```

## `tq artifact document unlink` {#artifact-document-unlink}

文書を残して1件の紐付けを解除します。

**構文**

```text
tq artifact document unlink <project-id> <document-id> <issue-id>
```

**使用例**

```sh
tq artifact document unlink "$PROJECT_ID" "$DOC_ID" "$ISSUE_ID"
```

## `tq artifact document delete` {#artifact-document-delete}

文書を削除します。先にすべての課題との紐付けを解除してください。

**構文**

```text
tq artifact document delete <project-id> <document-id>
```

**使用例**

```sh
tq artifact document delete "$PROJECT_ID" "$DOC_ID"
```
