---
id: artifact
title: tq artifact
---

# tq artifact

A PR URL belongs to an issue. A Markdown document belongs to a project and can be linked to multiple issues, even across projects.

See [global options and arguments](../cli-reference.md). Replace example keys and IDs with your own values.

## `tq artifact set` {#artifact-set}

Register or replace the PR link. Use an absolute HTTP(S) URL with a host, no user information and at most 4,096 UTF-8 bytes.

**Syntax**

```text
tq artifact set <issue-id> --type pull_request <url>
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--type` | enum | Yes | — | `pull_request` |

**Example**

```sh
tq artifact set "$ISSUE_ID" --type pull_request "$PR_URL"
```

## `tq artifact delete` {#artifact-delete}

Remove the link from the issue. The PR remains on GitHub.

**Syntax**

```text
tq artifact delete <issue-id> --type pull_request
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--type` | enum | Yes | — | `pull_request` |

**Example**

```sh
tq artifact delete "$ISSUE_ID" --type pull_request
```

## `tq artifact document create` {#artifact-document-create}

Store a document without requiring an issue. Find the numeric project ID with `tq project list`.

**Syntax**

```text
tq artifact document create <project-id> --type <type> --title <title> --file <path|->
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--type` | enum | Yes | — | `reference_document` or `work_report` |
| `--title` | string | Yes | — | Document title |
| `--file` | path | Yes | — | UTF-8 Markdown, up to 100,000 bytes. Use `-` for stdin. |

**Example**

```sh
tq artifact document create "$PROJECT_ID" --type work_report --title "Test results" --file report.md
```

## `tq artifact document list` {#artifact-document-list}

List document metadata and IDs without bodies.

**Syntax**

```text
tq artifact document list <project-id>
```

**Example**

```sh
tq artifact document list 1
```

## `tq artifact document get` {#artifact-document-get}

Read a document with metadata.

**Syntax**

```text
tq artifact document get <project-id> <document-id> [--raw]
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--raw` | bool | No | `false` | Only the stored Markdown, preserving trailing newlines even in JSON mode |

**Example**

```sh
tq artifact document get 1 "$DOC_ID" --raw
```

## `tq artifact document update` {#artifact-document-update}

Supply at least one field. Changes are visible to every linked issue.

**Syntax**

```text
tq artifact document update <project-id> <document-id> [--title <title>] [--file <path|->]
```

| Option | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `--title` | string | No | — | Document title |
| `--file` | path | No | — | UTF-8 Markdown, up to 100,000 bytes. Use `-` for stdin. |

**Example**

```sh
tq artifact document update "$PROJECT_ID" "$DOC_ID" --file report.md
```

## `tq artifact document link` {#artifact-document-link}

Link the document to one issue. Use the owning project ID.

**Syntax**

```text
tq artifact document link <project-id> <document-id> <issue-id>
```

**Example**

```sh
tq artifact document link "$PROJECT_ID" "$DOC_ID" "$ISSUE_ID"
```

## `tq artifact document unlink` {#artifact-document-unlink}

Remove one link and keep the document.

**Syntax**

```text
tq artifact document unlink <project-id> <document-id> <issue-id>
```

**Example**

```sh
tq artifact document unlink "$PROJECT_ID" "$DOC_ID" "$ISSUE_ID"
```

## `tq artifact document delete` {#artifact-document-delete}

Delete the document. Unlink all issues first.

**Syntax**

```text
tq artifact document delete <project-id> <document-id>
```

**Example**

```sh
tq artifact document delete "$PROJECT_ID" "$DOC_ID"
```
