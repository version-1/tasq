---
id: issue-tracker
title: Issue Tracker
sidebar_position: 3
---

# Issue Tracker

The issue-tracker is the user-facing source of truth for Tasq work.

It stores projects, issues, issue artifacts, comments, attachment metadata, and summary data in
SQLite. It also serves the API used by `tq`, the Web UI, agents, and other
clients.

## Responsibilities

- Store and validate project, issue, comment, and attachment data as the single source of truth for Tasq work.
- Serve the project, issue, comment, attachment, workflow, and summary API used by `tq`, the Web UI, and agents.
- Associate issues with external artifacts such as pull-request URLs.

See [Architecture: issue-tracker](https://github.com/version-1/tasq/blob/main/docs/design/architecture.md#issue-tracker) for the full responsibility list and ownership boundaries.

## Issue Workflow

The diagram shows the standard workflow. `PATCH /api/v1/issues/{id}` validates
the status value but allows any defined status, even when no arrow connects
it to the current status.

```mermaid
stateDiagram-v2
  [*] --> backlog
  backlog --> ready
  ready --> in_progress
  in_progress --> review
  review --> done
  in_progress --> blocked
  ready --> blocked
  blocked --> ready
  blocked --> in_progress
  in_progress --> failed
  failed --> backlog
  ready --> cancelled
  in_progress --> cancelled
  backlog --> cancelled
  ready --> duplicate
  backlog --> duplicate
```

Once you resolve the blocker, run `tq issue ready <issue-id>` to return
the issue from `blocked` to `ready`.

`GET /api/v1/queue` groups `ready` issues by dependency status. Only `done`,
`cancelled`, and `duplicate` satisfy a dependency. Issues with no dependencies
or with all dependencies satisfied appear in `queued`. Any other dependency
status, including `blocked` or `failed`, keeps the dependent issue in `pending`.

## Automatic recovery with Auto OK

Auto OK is off by default for each issue. Turn it on in the issue card's actions
menu to queue a reply whenever the issue becomes `blocked`, regardless of the
reason. The tracker moves the issue to `ready` as it queues the reply. If the
issue is already `blocked`, this happens immediately.

Once dependencies are satisfied, the current run has ended, and a slot is free,
Tasq resumes the latest saved thread for one turn containing only `ok`. This
chat reply does not approve commands or file changes.

When Codex accepts `turn/start`, the tracker increments the reply count and
moves the issue to `in_progress` if it is still `ready`. The fifth accepted
turn runs, but Auto OK switches off and the next blocker leaves the issue
`blocked`. The setting and count survive service restarts. Switching from off
to on resets the count.

If delivery fails before acceptance, Auto OK switches off and the issue returns
to `blocked`. Check the [recovery guide](../../guides/recover-blocked-session.md)
before resuming manually.

## Data Shape

Each issue has a project, title, description, status, priority, optional assignee, timestamps, comments, optional image attachments, and an `artifacts` array. The initial artifact is one `pull_request` URL per issue. Markdown descriptions and comments can reference uploaded images with `attachment://<id>` URLs.

The issue-tracker API returns JSON success responses as `{ "data": ..., "meta": {} }` and error responses as `{ "error": { "code": "...", "message": "..." }, "meta": {} }`.
