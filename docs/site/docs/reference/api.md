---
id: api
title: API
sidebar_position: 2
---

# API

The issue-tracker is the user-facing Tasq API. It owns project, issue, artifact, comment, change-request, attachment, workflow, and summary data.

## Response Envelope

Success responses use:

```json
{ "data": {}, "meta": {} }
```

Error responses use:

```json
{ "error": { "code": "invalid_request", "message": "..." }, "meta": {} }
```

## Issue-Tracker Endpoints

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/api/v1/health` | Health check. |
| `GET` | `/api/v1/summary` | Board and project summary. |
| `GET` | `/api/v1/projects` | List projects. |
| `POST` | `/api/v1/projects` | Create a project. |
| `GET` | `/api/v1/projects/{id}` | Read a project. |
| `PATCH` | `/api/v1/projects/{id}` | Update a project. |
| `GET`, `PATCH` | `/api/v1/settings` | Read or update global settings. |
| `GET`, `PATCH` | `/api/v1/projects/{id}/settings` | Read or update project settings. |
| `POST` | `/api/v1/projects/{id}/migrate` | Preview or request migration. |
| `POST` | `/api/v1/projects/{id}/operations` | Request a managed project operation. |
| `DELETE` | `/api/v1/projects/{id}` | [Delete a legacy project](#project-deletion). |
| `GET` | `/api/v1/projects/{id}/workflow` | Read stored workflow override. |
| `PUT` | `/api/v1/projects/{id}/workflow` | Store workflow override. |
| `DELETE` | `/api/v1/projects/{id}/workflow` | Remove workflow override. |
| `POST` | `/api/v1/projects/{id}/check` | Validate project setup. |
| `GET` | `/api/v1/projects/{id}/artifacts/documents` | List project-owned document artifact metadata. |
| `POST` | `/api/v1/projects/{id}/artifacts/documents` | Create a project-owned document artifact. |
| `GET` | `/api/v1/projects/{id}/artifacts/documents/{documentId}` | Read one project-owned document artifact. |
| `PATCH` | `/api/v1/projects/{id}/artifacts/documents/{documentId}` | Update one project-owned document artifact. |
| `DELETE` | `/api/v1/projects/{id}/artifacts/documents/{documentId}` | Delete an unlinked project-owned document artifact. |
| `POST` | `/api/v1/projects/{id}/artifacts/documents/{documentId}/links/issues/{issueId}` | Link a document artifact to an issue. |
| `DELETE` | `/api/v1/projects/{id}/artifacts/documents/{documentId}/links/issues/{issueId}` | Remove an issue link. |
| `GET` | `/api/v1/issues` | List issues. |
| `POST` | `/api/v1/issues` | Create an issue. |
| `POST` | `/api/v1/issues/states` | Read issue states in bulk. |
| `GET` | `/api/v1/queue` | List issues that are eligible for agent execution, including dependency-derived queue status. |
| `GET` | `/api/v1/issues/{id}` | Read an issue. |
| `PATCH` | `/api/v1/issues/{id}` | Update an issue. |
| `POST` | `/api/v1/issues/{id}/auto-ok-result` | The orchestrator claims a pending Auto OK reply and reports acceptance or failure. |
| `PUT` | `/api/v1/issues/{issueId}/artifacts/{type}` | Create or update an artifact. |
| `DELETE` | `/api/v1/issues/{issueId}/artifacts/{type}` | Delete an artifact. |
| `GET` | `/api/v1/issues/{issueId}/artifacts/documents` | List document artifact metadata. |
| `POST` | `/api/v1/issues/{issueId}/artifacts/documents` | Create a document artifact. |
| `GET` | `/api/v1/issues/{issueId}/artifacts/documents/{documentId}` | Read one document artifact. |
| `PATCH` | `/api/v1/issues/{issueId}/artifacts/documents/{documentId}` | Update a document artifact. |
| `GET` | `/api/v1/issues/{issueId}/comments` | List comments. |
| `POST` | `/api/v1/issues/{issueId}/comments` | Add a comment. |
| `PATCH` | `/api/v1/comments/{id}` | Update a comment. |
| `GET` | `/api/v1/issues/{issueId}/change-requests` | List change requests for an issue. |
| `POST` | `/api/v1/issues/{issueId}/change-requests` | Create an open change request. |
| `GET` | `/api/v1/change-requests/{id}` | Read a change request. |
| `PATCH` | `/api/v1/change-requests/{id}` | Edit the body while `open`, or perform an allowed status transition. |
| `POST` | `/api/v1/change-requests/{id}/cancel` | Cancel an open or in-progress change request. |
| `GET` | `/api/v1/attachments` | List attachments. |
| `POST` | `/api/v1/attachments` | Upload an attachment. |
| `GET` | `/api/v1/attachments/{id}/content` | Download attachment bytes. |
| `DELETE` | `/api/v1/attachments/{id}` | Delete an attachment. |

Issue listing supports filters for `states`, `project_id`, `project_ids`,
`priorities`, `assignee`, and `search`. Sorting supports `sort_by` values
`id`, `priority`, `created_at`, and `updated_at` with `sort_direction` `asc` or
`desc`. Pagination uses `limit` and `offset`; `limit` is capped at `50`.

Comment listing supports `cursor` and `limit`. Attachment listing supports
`entity_type` and `entity_id`.

Change-request listing supports an optional `status` filter and `limit` from `1` to `100`, defaulting to `50`.

Issue responses always include an `artifacts` array, sorted by `type`, including `[]` when no artifacts exist. The initial `pull_request` artifact accepts only `data_value` on `PUT`; the server returns `type`, `data_type`, and `data_value`. `DELETE` returns an empty `204`. Invalid types or URLs return `400`; a missing issue or artifact returns `404`.

Document artifacts store Markdown separately from URL artifacts and are owned by a project. A document has a server-generated ID, `type` (`reference_document` or `work_report`), title, and body. It may have no issue links or link to several issues, including issues in other projects; every link shares the same body. Use the project routes as the canonical create, read, update, delete, link, and unlink API. Lists omit bodies, individual reads return the exact stored Markdown, and `PATCH` preserves omitted fields. A linked document cannot be deleted (`409`). Deleting an issue removes only its links. The issue document routes remain for compatibility: creation also creates its initial issue link, and reads require that link. Updating through an issue route is rejected when its owner is another project.

The current service has no authentication or authorization middleware. Project ownership is a data boundary for a future policy layer; a cross-project issue link does not grant access.

Change requests capture additional work for a later agent run. Creation sets the status to `open`. Allowed transitions are `open` to `in_progress` or `canceled`, and `in_progress` to `resolved` or `canceled`. Resolved and canceled requests are immutable. Cancellation is a state transition; there is no physical delete endpoint.

### Auto OK settings and delivery results

Set `autoOk` (default `false`) with `PATCH /api/v1/issues/{id}` to control [automatic recovery](../getting-started/concepts/issue-tracker.md). Enabling it on a `blocked` issue queues a reply and moves the issue to `ready`.

The orchestrator uses `POST /api/v1/issues/{id}/auto-ok-result` with the reservation's `generation` in each request. Duplicate or stale reports leave the issue unchanged.

1. Immediately before `turn/start`, set `phase` to `claim` to claim the reservation.
2. Omit `phase` when reporting the result. An empty or omitted `error` records acceptance and increments `autoOkCount`. If still `ready`, the issue moves to `in_progress`. The fifth acceptance switches Auto OK off with `autoOkStopReason` set to `limit`.
3. To report failure before acceptance, supply the reason in `error`. The count stays unchanged, Auto OK switches off with `autoOkStopReason` set to `error`, and the issue returns to `blocked`.

## Project deletion {#project-deletion}

Managed projects reject direct deletion with `409` (`projects.delete.managed`). Use `tq project remove KEY` to archive first. Only request `tq project purge KEY` if you intend to permanently delete the archived project. The following rules apply to legacy projects.

`DELETE /api/v1/projects/{id}` returns `204` with no body on success. This permanently deletes the project, its issues, issue dependencies, comments, attachment records and files under the tracker home, and stored workflow overrides. The registered project directory and Git worktrees remain unchanged.

Both services must share the same `$TQ_HOME/system` with file locking enabled.
Keep the tracker and orchestrator databases paired. Switching trackers can cause unrelated run history with the same issue IDs to be deleted.

The tracker returns `409` (`projects.delete.running_runs`) while the project is in use. Retry after execution finishes. The tracker records deleted issue IDs in the deletion transaction. The orchestrator removes their runtime data on its next successful poll, including after a restart.

## Contract Sources

The [issue-tracker OpenAPI document](https://github.com/version-1/tasq/blob/main/docs/openapi/issue-tracker.yml) and [orchestrator OpenAPI document](https://github.com/version-1/tasq/blob/main/docs/openapi/orchestrator.yml) define request parameters, bodies, responses, and error status codes. This page is the concise endpoint and behavior reference.

## Attachments

Attachment uploads use multipart form data with `entity_type`, `entity_id`, and `file`. Supported image types are PNG, JPEG, GIF, and WebP up to 5 MiB.

Attachment bytes live under `$TQ_HOME/system/data/attachments`. SQLite stores metadata and relative paths so `TQ_HOME` can move without rewriting rows.

## Orchestrator API

The orchestrator exposes loopback HTTP APIs for runtime inspection. It is not
the user-facing issue mutation API.

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/api/v1/state` | Inspect running and retrying runs plus aggregated runtime metadata. |
| `POST` | `/api/v1/refresh` | Request an orchestrator refresh when a refresher is configured. |
| `GET` | `/api/v1/{issue_identifier}` | Inspect runtime state, runs, workspace path, and recent events for one issue. |
| `GET` | `/api/v1/{issue_identifier}/runs/{run_id}/conversations` | Read conversation events for a run. |

`issue_identifier` accepts the orchestrator issue identifier form such as
`issue-12`.
