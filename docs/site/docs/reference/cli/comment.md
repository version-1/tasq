---
id: comment
title: tq comment
---

# tq comment

Record progress and handoffs on an [issue](issue.md).

See [global options and arguments](../cli-reference.md). Replace example keys and IDs with your own values.

## `tq comment add` {#comment-add}

Post a comment. If an attachment fails, check the comment list before retrying. The comment is created before the image is uploaded.

**Syntax**

```text
tq comment add <issue-id> --body <text> [options]
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--body` | string | Yes | — | Summary |
| `--details` | Markdown | No | — | Preserves line breaks and code fences |
| `--type` | enum | No | `general` | `general`, `progress`, `blocker`, `handoff` |
| `--author` | string | Conditional | [Auto](../cli-reference.md#environment) | Required if no default author is available |
| `--attach` | path | No | — | PNG, JPEG, GIF or WebP image |

**Example**

```sh
tq comment add "$ISSUE_ID" --type progress --body "Tests passed" --details "12 tests passed."
```

## `tq comment list` {#comment-list}

List comments. Use JSON to read Markdown details separately from the summary.

**Syntax**

```text
tq comment list <issue-id>
```

**Example**

```sh
tq --output json comment list 101
```
