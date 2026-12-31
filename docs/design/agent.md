# Agent management and execution

The standalone service `agent` owns its SQLite database, scheduler, local
management HTTP listener and shared Codex app-server. Issue Tracker owns Projects
and issues. Orchestrator retains its separate Symphony lifecycle and run history.
Web and the operator CLI resolve Project keys to numeric IDs and use the
[Agent OpenAPI contract](../openapi/agent.yml). No other service reads Agent tables.

AI tools can only invoke structured, allowlisted operations through a fixed
`tq` executable (`tqdev` in development). Inject the owning Project and check
all target and related IDs before allowing Project reads, issue reads, creation
and edits, and comment reads and posts. Fail closed if ownership cannot be
verified. Do not expose management HTTP, Agent commands, raw API, arbitrary
arguments, files, endpoint overrides, deletion or configuration changes.

## Running the service

For development, use the same `TQ_HOME` for migration and startup. Put
`codex` on PATH and check `codex login status` as the user starting Agent.
Use the directory containing `tqdev` below.

```sh
tqdev migrate agent
go run -ldflags="-X github.com/version-1/tasq/internal/config.defaultHomeProfile=dev" ./cmd/agent -bin-dir /absolute/bin
```

| Flag | Default | Constraint |
| --- | --- | --- |
| `-addr` | `127.0.0.1:37654` | Loopback IP and nonzero port |
| `-tracker-url` | `http://127.0.0.1:37651` | HTTP(S) origin without credentials |
| `-bin-dir` | Agent executable directory | Absolute directory containing the profile's CLI |
| `-limit` | `10` | Positive concurrent Run count |
| `-timeout` | `30m` | Positive Go duration per turn |
| `-model` | Codex setting | Start with an ASCII letter or digit, then letters, digits, dots, underscores or hyphens |
| `-reasoning-effort` | Codex setting | `none`, `minimal`, `low`, `medium`, `high`, `xhigh` |

Set `TQ_AGENT_URL=http://127.0.0.1:37654` for management clients. The service
locks `system/data/agent.sqlite.lock` and binds the port before recovery.
It serves requests after recovery and starts the shared app-server on demand.
Project checks time out after five seconds. A CLI failure returns 500 before
mutation. SIGINT and SIGTERM stop admission, interrupt turns and reap the child.

## AI tool permissions

Bind `tools.New` to the Task's numeric Project ID, absolute CLI directory,
tracker URL and development mode in trusted service code. Pass only the flat
JSON object to `Execute`. The required `operation` selects one row.

| Operation | Accepted fields | Scope |
| --- | --- | --- |
| `project.get` | None | Return the owner's ID, key, name and description |
| `issue.list` | None | Inject the owner's key and verify every row and dependency |
| `issue.get` | `issueId` | Verify the issue and its direct dependencies |
| `issue.create` | Required `title`, optional issue fields | Inject the owner's key and verify dependencies |
| `issue.update` | `issueId` and at least one issue field | Verify the target, current and requested dependencies |
| `comment.list` | `issueId` | Verify the issue and each comment's parent |
| `comment.add` | `issueId`, `body`, optional `type` | Verify the issue and set author to `codex` |

Issue fields are `title`, `description`, `status`, `priority`, `assignee` and
`dependency_ids`. An empty array clears dependencies on update. Duplicate,
unknown and null fields fail before launch. The internal Project list resolves
the owner's key and never reaches the caller. The executor passes values as
single flag arguments and discards subprocess diagnostics. If verification
fails after a write, check tracker state before retrying.

Keep Project keys stable during creation. The CLI resolves the key again
before posting the issue. If an administrator reassigns that key between
the two lookups, the executor can reject the response but cannot undo the
write. Preventing this race requires the CLI to check the expected numeric
Project ID before posting.

Run `go test -race ./internal/agent/tools -args -tqdev-dir=/absolute/bin`
with the directory containing `tqdev` to exercise two Projects on a temporary
loopback tracker. Without the flag the package runs its fake CLI tests only.

## Project and cross-project task lists

`GET /api/v1/projects` returns IDs, keys and names from the default Tracker project
list, including projects without tasks. `GET /api/v1/tasks` returns ownership,
schedule, enablement and current state ordered by project ID then task ID.
`latest_result` contains the ID, status and finish time of the highest-ID terminal
Run, or `null` if none has finished. A new active Run leaves the previous result
visible. Use the individual Run API for output.

Empty lists return 200 with `[]`. Tracker failures and duplicate IDs or keys
return 502. If an owner ID is missing, for example after archival, the task
list returns 409 without partial results.

### All Tasks in the standalone app

Open `/` to compare tasks across projects. The sidebar includes projects
without tasks. Selecting one keeps the name and state filters. For example,
`/?project=2&q=report&state=running` shows running tasks in project 2 whose
names contain “report”, ignoring case. Remove `project` to search all projects.

The list, task settings and run history show dates in Agent local time.
The zone appears beside each timestamp.
The result column keeps the previous terminal result during an active run.
An active first run has no completed result. A missing next date means no
run is scheduled. Select a task name to open its project-scoped detail route.
Browser Back restores the filters and scroll position. If either list fails,
select Retry to reload both lists.

### Enable or disable tasks

Use a row switch to change one task. To change several, select rows and
choose **Enable** or **Disable**. The header checkbox selects all visible
rows. Changing the project, search or state filter clears the selection.

Each attempt reads the task's current settings before replacing them with
the requested enabled state. Tasks already in that state need no write.
The list reloads after the batch. Successful changes remain in place.
The summary shows counts and a reason for each failure. **Retry visible
failures** repeats the original action only for failed tasks still in view.
Clear filters to include hidden failures. Starting a new operation replaces
the previous summary.

### Edit selected tasks

Select rows, choose **Bulk edit** and check the target count. Select the
fields to change and choose **Apply to selected tasks**. Names and
instructions cannot be blank. To disable tasks, select **Change enabled
state** and choose **Disabled**. Leave the field unchecked to keep each
task’s current state.

Changing the schedule replaces the start time and frequency together.
Wait for the Agent preview before applying. Choosing **Once** removes
the previous Cron expression.

Each attempt reads the latest settings for each task and sends a full
`PUT` with only the selected fields changed. A failed read skips that
write. **Retry visible failures** reapplies the same edits to fresh
settings for the failed rows in view.

### Task settings and run history

Select a project and choose **New task** to open `/projects/:projectId/tasks/new`.
Select at least one destination. The current project is selected initially.
Each selected project receives one independent task. New tasks start disabled
unless you select **Enabled**.

Choose **Copy task** in Settings to start with the saved name, instructions,
start time and repeat schedule. You can include the original project.
Copies always start disabled with their own IDs, conversations and run histories.

A single success opens `/projects/:projectId/tasks/:taskId`. For multiple
destinations, open each created task from the results. **Retry failed destinations**
resends the submitted settings only to projects that rejected creation (400 or 404).
If the response is missing or unreliable, check the linked project list before
creating another task. The form never retries an uncertain result.

The detail page verifies both IDs before showing controls. Deleting a task
also removes its history after confirmation.

Choose **Once**, **Hourly**, **Daily**, **Weekdays**, **Weekly** or **Monthly**.
For example, **Weekdays** at 09:00 uses `0 9 * * 1-5` in the Agent time zone.
Choose **Custom Cron** to enter five fields directly. Saved expressions
that cannot be reproduced exactly by a preset open in this mode.
**Once** omits the Cron field when saving.

**Start now** uses the Agent clock at preview time. Otherwise, enter a start
in the displayed zone. The preview shows the first occurrence from that start.
Save becomes available when the Agent accepts the current settings.
For named regions, the editor rejects missing times during a spring transition
and preserves the saved occurrence of an ambiguous time in autumn.
For a zone abbreviation, the editor uses the offset returned by the Agent.

The header shows the saved task name above **Settings** and **Run history**.
Settings opens by default. Append `?tab=history` to the task URL to open its run history directly.
Switching between **Settings** and **Run history** keeps unsaved edits.
**Run saved task** uses the saved instructions and requires an enabled task.
You can cancel a queued or running execution. Expand a run to inspect its
instructions, final answer or error. Confirming **Reset session** starts a
new conversation on the next run and keeps the history.

## Ownership and requests

A Project can have many Tasks. A single transaction creates one Task, one
dedicated Agent and one persistent Session with a null `thread_id`. Project ID
is fixed by the path. Every Run belongs to that Task. Scope lookups by all
ancestors, returning 404 for missing or mismatched IDs. Reject invalid bodies
and IDs with 400 before any mutation. Refresh after 409.

Examples relative to `/api/v1/projects/1/tasks` use Task 7 and Run 10.
Responses are direct JSON. See schema examples for complete bodies.

| Request | Effect and response |
| --- | --- |
| POST collection | `{"name":"Report","instruction":"Summarize issues","repeat":false}` → 201 Task |
| GET collection / GET `/7` | 200 Task array / Task |
| PUT `/7` | Replace all writable fields using the ReplaceTask example → 200 Task |
| POST `/7/runs` | 202 queued Run, including its ID |
| POST `/7/runs/10/cancel` | 200 cancelled Run or 409 `run_finished` |
| POST `/7/session/reset` | 200 Task with null thread ID |
| GET `/7/runs` / GET `/7/runs/10` | 200 Run array newest ID first / Run with saved output |
| DELETE `/7` | 204 empty body, remove Agent, Session and all Runs atomically |

## Scheduling

Preserve multiline instructions. Creation defaults `enabled` to true and
`started_at` to the current instant. Use RFC 3339 timestamps with offsets.
Reject the literal `now`. Only the service writes `scheduled_at`.

- With `repeat=false`, omit `cron_formula`. The first due instant equals
  `started_at`. Consume it at scheduled admission or skip, even on failure.
- With `repeat=true`, require numeric five-field cron in service local time
  (minute 0–59, hour 0–23, day 1–31, month 1–12, weekday 0–6, Sunday 0).
  Validate lists, ascending ranges, wildcards and positive steps. Reject invalid
  ranges before saving. Use the first match at or after start. At 14:30,
  `0 9 * * *` first fires tomorrow at 09:00. After processing, advance past
  now. Compare actual instants across daylight saving changes.
- Disabled Tasks have no next date and reject manual runs with 409
  `task_disabled`. Re-enabling resumes an unconsumed single date or the
  next cron match. Changing start or recurrence rebuilds the schedule.
  Other edits preserve consumption. Manual runs leave the schedule intact.
- An active Run sets Task state to `queued` or `running` and supplies
  `active_run_id`. Otherwise a consumed one-shot is `completed`, all others
  are `idle`. A completed Task can run manually or become recurring.

### Preview before saving

POST `/api/v1/projects/{project_id}/tasks/schedule-preview` with
`{"repeat":true,"cron_formula":"0 9 * * *"}` or `{"repeat":false}`.
Optionally include `started_at`. The response gives the effective
`started_at` and first `scheduled_at` for a new enabled Task. Send that
`started_at` when creating the Task to preserve the same reference instant.
Preview never writes to the database or queue.

Display the scheduled instant using `utc_offset_seconds` (seconds east of UTC)
and `time_zone` (Agent location name or local abbreviation). Both refer to
the due instant. A one-shot may retain the input offset in `scheduled_at`.
HTTP 400 distinguishes `invalid_started_at`, `invalid_cron_formula` and
`invalid_input` for malformed bodies.

### Calculating occurrences

`internal/agent/schedule` takes the current instant and service time zone as
inputs. A one-shot preserves fractional seconds. Cron matches at second zero.
A step such as `5/15` in the minute field selects 5, 20, 35 and 50. When both
day of month and weekday are restricted, either can match. An unrestricted
`*` or `*/1` leaves the other field in control.

Skip nonexistent local times. When the clock moves back, both occurrences of
the same local minute are eligible in chronological order. After processing,
skip all occurrences through the current instant. For example, if processing
ends between two occurrences of 01:30, the second one is still eligible.

Search up to eight years ahead, including the endpoint, to cover the gap
between leap days in 2096 and 2104. If no match exists in that window
(for example, February 31), return a calculation error. Only a consumed
one-shot returns an empty next occurrence without an error.

## Transitions

Serialize operations per Agent. Atomically advance the schedule and insert a
Run. A due occurrence during active work records `skipped` with reason `busy`.
Dispatch FIFO into configurable slots (default 10). Claim once, snapshot the
latest instruction and start or resume the Session using the returned
[thread ID](../symphony/CODEX_APP_SERVER.md).

| Operation | queued | running |
| --- | --- | --- |
| Read Task or history | Allowed | Allowed |
| Edit | Applies at claim | Next Run only |
| Disable | Cancel queued Run | Current Run continues |
| Manual Run | 409 `agent_busy` | 409 `agent_busy` |
| Cancel | Remove from queue | Stop the target turn |
| Reset Session | Allowed before claim | 409 `agent_running` |
| Delete | Remove queued work too | 409 `agent_running` |

Idle and completed Tasks allow edits, reset and deletion. Reset detaches the
thread while preserving history and the Session record. Reset and deletion
durably enqueue old thread disposal. Edits retain conversation context.

Queued cancellation has no start or instruction. Running ends as `succeeded`
with a final answer, `failed` with an error, `cancelled`, `timed_out` or
`interrupted`. Timeout (default 30 minutes, configurable) stops the turn.
Cancellation and timeout keep the Session. Commit the first terminal outcome
and release its slot once. Ignore late events. No automatic retry.

## Shared Codex process

Use one `internal/agent/codex.Client` per service. Give `New` an absolute,
service-owned working directory (`$TQ_HOME/system/agent-codex`) outside project
checkouts. The app-server receives only the caller's `HOME` and `CODEX_HOME`.
Resolve relative paths before changing directories and default an empty or
unset `CODEX_HOME` to `$HOME/.codex`. This shares the normal Codex login and
trusted provider configuration. Do not copy credentials into the working
directory. Keep raw provider errors out of Run history and logs.
The service trusts the installed Codex binary and its
stdio metadata. The restrictions below apply to model actions. Codex itself
still needs provider access and local state.

Pass a Project-bound executor as `RunRequest.Tools`. The client binds the
returned thread ID to the Agent and the executor's Project before `Bind`.
Only the matching active turn can call the unqualified `tq` function through
`item/tool/call`. The client rejects duplicate call IDs within a turn,
other tools and approval requests. Only arguments reach the executor.

Require a complete SemVer `thread.cliVersion` of at least 0.179.0 in
`thread/start`. A missing, malformed or older version stops the Run before
`turn/start`. Check the failed field in the Run error and compare the
reported version with `codex --version` on the Agent host. The error omits
raw response data and untrusted version identifiers.

Start a fresh ephemeral thread for
`isolatedDynamicTools`. This mode removes built-ins, inherited instructions
and MCP. Require explicit confirmation of isolation, version, empty
environments, read-only sandbox, disabled network and the never-approve
policy before sending a task. Each turn also selects no environments.
Reuse a live thread only for the same Agent and Project. Reject ownership
conflicts. If the saved ID is missing after a restart or disconnect, the next
Run starts a fresh isolated thread. The previous conversation is lost, but
Run history remains. Replace the saved ID only if it still matches the value
read at the start of the Run. If saving fails, do not send instructions.
Never use `thread/resume` because it cannot attest isolation.
Reset passes an empty ID. `Archive` unsubscribes live ephemeral threads.

Run `go test -race ./internal/agent/codex -run TestRealIsolation -count=1 -real-isolation`
with Codex CLI 0.179.0 or later and `tqdev` on PATH. Two concurrent Projects share an
app-server with loopback model and tracker fixtures. Check the catalog,
Project results, eight unsupported calls per turn, filesystem markers and
tracker request counts. CI runs this test with the latest Codex CLI.

## Recovery before accepting requests

Capture a startup cutoff. Mark running work `interrupted`, restore queued work
in order and retain Session bindings. Record missed enabled dates through the
cutoff as `skipped` with reason `downtime` and the original due instant.
Never replay them. Consume one-shots and advance recurring schedules beyond
the cutoff atomically with history. New immediate Tasks bypass this sweep.
