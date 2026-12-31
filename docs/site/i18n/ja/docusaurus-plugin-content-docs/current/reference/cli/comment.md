---
id: comment
title: tq comment
---

# tq comment

[課題](issue.md)に進捗や引き継ぎを記録します。

[共通オプションと引数](../cli-reference.md)を確認し、例のキーや ID は手元の値に置き換えてください。

## `tq comment add` {#comment-add}

コメントを投稿します。画像はコメント作成後にアップロードするため、添付に失敗した場合は再送前に一覧を確認してください。

**構文**

```text
tq comment add <issue-id> --body <text> [options]
```

| オプション | 型 | 必須 | 既定値 | 説明 |
| --- | --- | --- | --- | --- |
| `--body` | string | 必須 | — | 要約 |
| `--details` | Markdown | 任意 | — | 改行とコードブロックを保持 |
| `--type` | enum | 任意 | `general` | `general`, `progress`, `blocker`, `handoff` |
| `--author` | string | 条件付き | [自動解決](../cli-reference.md#environment) | 投稿者を解決できない場合は必須 |
| `--attach` | path | 任意 | — | PNG、JPEG、GIF、WebP 画像 |

**使用例**

```sh
tq comment add "$ISSUE_ID" --type progress --body "Tests passed" --details "12 tests passed."
```

## `tq comment list` {#comment-list}

コメントを一覧表示します。JSON では要約と Markdown の詳細を別々に取得できます。

**構文**

```text
tq comment list <issue-id>
```

**使用例**

```sh
tq --output json comment list 101
```
