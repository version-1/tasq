# Issue and Queue Status

This document defines `issue.status`, system-wide `queueStatus`, and the expected issue workflow. For field-level schema details, see [schema.md](schema.md). For API response shapes, see [api.md](api.md).

## Ownership

The issue-tracker owns `issue.status`, dependency edges, and system-wide queue eligibility. `queueStatus` describes an issue from that queue perspective. It is not stored in the database; `GET /api/v1/summary` returns the current queue status for each issue.

The API validates that `issue.status` is one of the allowed enum values. It does not enforce a strict state machine for every update. CLI shortcuts and orchestrator flows follow the standard transitions below, but `PATCH /api/v1/issues/{id}` can set any valid status.

## `issue.status`

| Status | Meaning | Queue/dependency role |
| --- | --- | --- |
| `backlog` | Draft or planned work that is not ready to dispatch. | Active dependency status. Queue status is `backlog`. |
| `ready` | Work is ready to be considered for dispatch. | Active dependency status. Queue status is `pending` or `queued` depending on dependencies. |
| `in_progress` | Work has been picked up and is being processed. | Active dependency status. Queue status is `processing`. |
| `review` | Work is waiting for human review or final validation. | Active dependency status, because downstream work should wait for review to finish. Queue status is `inactive`. |
| `blocked` | Work cannot proceed without external input or a resolved blocker. | Blocking dependency status. Queue status is `inactive`. |
| `failed` | Work ended unsuccessfully. | Blocking dependency status. Queue status is `inactive`. |
| `cancelled` | Work was intentionally stopped and should not continue. | Satisfied dependency status. Queue status is `inactive`. |
| `duplicate` | Work is represented by another issue. | Satisfied dependency status. Queue status is `inactive`. |
| `done` | Work is complete. | Satisfied dependency status. Queue status is `completed`. |

Active dependency statuses are `backlog`, `ready`, `in_progress`, and `review`.

Satisfied dependency statuses are `done`, `cancelled`, and `duplicate`. Every other dependency status, including `blocked` and `failed`, keeps dependent ready issues pending.

## `queueStatus`

`queueStatus` is an issue-level status from the system-wide queue perspective. `GET /api/v1/summary` includes the current value on each `IssueSummary`, but summary does not own the queue model.

| `queueStatus` | Derivation |
| --- | --- |
| `backlog` | `issue.status` is `backlog`. |
| `pending` | `issue.status` is `ready` and at least one dependency is still active. |
| `queued` | `issue.status` is `ready` and no dependency is active. |
| `processing` | `issue.status` is `in_progress`. |
| `completed` | `issue.status` is `done`. |
| `inactive` | `issue.status` is outside the queue flow: `review`, `blocked`, `failed`, `cancelled`, or `duplicate`. |

`GET /api/v1/queue` is the dispatch-facing queue view: it only returns `ready` issues split into `queued` and `pending` arrays. `queueStatus` uses the same queue model but classifies every issue so summary consumers can display the board without reimplementing queue rules.

## Standard Transitions

These transitions describe the expected workflow. They are not the complete set of API-permitted updates.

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

Common CLI shortcuts map to these status updates:

| Command | Result |
| --- | --- |
| `tq issue draft <id>` | Sets `issue.status` to `backlog`. |
| `tq issue ready <id>` | Sets `issue.status` to `ready`. |
| `tq issue cancel <id>` | Sets `issue.status` to `cancelled`. |
| `tq issue close <id>` | Sets `issue.status` to `done`. |
| `tq issue update <id> --status <status>` | Sets any valid `issue.status`. |

## Issue Auto OK

Each issue card's action dropdown has a checkable Auto OK item, initially OFF.
The issue-tracker persists
the setting and accepted-reply count across browser reloads and service restarts.
An OFF-to-ON transition resets the count; sending ON again does not reset it.

When an enabled issue becomes `blocked`, regardless of the reason, the tracker
atomically marks an automatic reply pending and moves it to `ready`. Enabling an
already blocked issue does the same immediately. The ordinary queue still
enforces dependencies and available run slots; a running attempt must finish
before another attempt can start. Closing the browser does not stop this flow.

The dispatcher resumes the latest stored thread and sends exactly `ok` as a
single turn, without workflow, continuation, or change-request instructions.
Open change requests remain available for a later ordinary continuation.
Acceptance of `turn/start` increments the count and moves a still-ready issue to
`in_progress`. Each accepted reply adds a `tasq-auto-ok` progress comment and an
`auto_ok_reply` runner event. On the fifth accepted reply, Auto OK switches OFF
with stop reason `limit`; that fifth turn still runs. A subsequent blocker stays
blocked. Counts do not reset on task progress or service restart.

Workspace preparation, missing resume threads, startup, or reply acceptance
failures switch Auto OK OFF with stop reason `error`, restore `blocked`, and add
a blocker comment without incrementing the count. An error after acceptance is
an ordinary run failure and may trigger the next automatic reply. Turning OFF
before dispatch cancels the pending reply and restores `blocked`. Turning OFF
then ON resets the counter and creates a new generation, so an acknowledgement
from the prior generation cannot affect the new cycle.

Pending replies carry a persisted generation. Immediately before `turn/start`,
the orchestrator claims the reservation with `POST /api/v1/issues/{id}/auto-ok-result`
and `phase: "claim"`. The later delivery acknowledgement records history, count, and
stop state in one tracker transaction. Lifecycle updates after the claim do not discard
that acknowledgement: if the agent blocks again first, the acknowledgement counts and
reserves the next generation (until the fifth reply disables Auto OK). Duplicate or
obsolete generations do not change state.
This does not provide a distributed exactly-once guarantee across app-server
acceptance and an abrupt crash before the tracker acknowledgement.

Auto OK sends conversational input; command/file-change approval requests still
follow the [app-server approval policy](../symphony/CODEX_APP_SERVER.md).

## Orchestrator Notes

The orchestrator reads `GET /api/v1/queue` and dispatches only issues in the endpoint's `queued` array. Dependency resolution remains in the issue-tracker so orchestrator workers do not duplicate queue eligibility logic.

The orchestrator reports failures with the run ID. The tracker applies the [issue action rules](api.md#issue-actions) to the current status and records a blocker comment when applicable.

## Issue Auto Merge

In Review, open the card’s **…** menu. Auto Merge replaces Auto OK. Switching it
on immediately requests one merge. Hover over a disabled item or focus it to
see why it is unavailable. Alternatively, run `tq issue auto-merge <id>`.
The orchestrator requires a resumable thread, no queued or running task, and a
`pull_request` artifact matching `https://github.com/OWNER/REPO/pull/NUMBER`.
The tracker stores the pending URL in `autoMergeUrl`. Only queue clients requesting
`include_auto_merge=true` receive these review issues. The run keeps the original
URL and checks it again before sending the instruction. Once the turn starts,
the menu item disappears and Auto OK turns off to prevent a blocker from
triggering an automatic reply. The card displays **Auto Merging**.

The agent marks drafts ready, resolves conflicts, repairs CI, and waits for
required reviews and checks. It uses the repository's default merge method
when repository settings and target branch rules allow it. If the default is
unknown or disallowed, it chooses the first allowed method in this order:
merge commit, squash, rebase. It tries another allowed method only if GitHub
explicitly rejects the chosen method. Each attempt targets the checked head
and respects branch protections.

The agent confirms the merge before setting Done. It comments and sets Blocked
when it cannot proceed.
The orchestrator does the same on timeout, failure or recovery of an interrupted
run. Existing turn and stall limits apply. There is no automatic replay.

While **Auto Merge Pending** is visible, switch off or choose **Cancel**.
This clears the queued request, including during preparation. If instruction
delivery has begun, cancellation stops the run and checks the result.
**Stopping** prevents duplicate actions. For an unverified result, use **Open PR**
and retry from the menu. Use **Stop** or `tq issue auto-merge <id> --stop` to interrupt the run.
A verification turn resumes the thread to check whether the merge already
happened. It cannot retract a submitted GitHub request. Unmerged and unknown
results stay in review. Check the PR manually before retrying an unverified
result. Use `--status` to inspect the state. Supply `--orchestrator-url URL`
after the ID when local service discovery is unavailable.

Upgrade both databases with `tq migrate` and `tq migrate orchestrator`
before starting the updated services.
