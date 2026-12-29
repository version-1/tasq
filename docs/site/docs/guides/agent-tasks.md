---
id: agent-tasks
title: Agent tasks in the CLI and Agent UI
---

# Agent tasks in the CLI and Agent UI

The standalone Agent service schedules tasks and keeps their conversations and run history.
The orchestrator handles Issue workflows separately. The CLI and Agent UI must use the same
Issue Tracker and Agent pair. Project IDs are local to the tracker.

## Start a development bundle

Use a development bundle whose `tqdev service --help` lists all four services and whose
`tqdev agent task --help` lists task actions. Run these commands from a user shell
with the services stopped. Check the selected home before migrating. Development
defaults to `~/.tasq-dev` unless `TQ_HOME` overrides it.

If this shell still points to the release home, run `export TQ_HOME="$HOME/.tasq-dev"` to select the default development home. Check `tqdev config` before continuing.

```sh
tqdev migrate
tqdev migrate orchestrator
tqdev migrate agent
tqdev service start
tqdev service status
```

Check that all four services are `running`. [Verify Codex and its login](../getting-started/setup-guide.md#codex-authentication) before the first run. Replace the [default ports](../getting-started/install.md#services) below with the tracker and Agent ports reported by status.

```sh
export TQ_API_URL=http://127.0.0.1:37651
export TQ_AGENT_URL=http://127.0.0.1:37654
tqdev project list
```

The task CLI requires the Agent URL. An explicit `--agent-url` after the action and IDs
overrides the environment.

Open a project in Issue Tracker and select Agent at the bottom of the sidebar.
The same tab opens that project's tasks. Use the selector again to return to Issues.
You can also open the Agent origin directly. Detail links use numeric IDs at
`/projects/:projectId/tasks/:taskId`. Keeping the same home preserves task and run IDs.

## Try a task

Use a disposable registered project. Replace `demo`, task ID `7` and run ID `10`
with values from your output. The future start keeps the first scheduled run out
of the way while you edit and test manually.

```sh
tqdev agent task create --project demo --name Report --instruction 'List open issues' --started-at 2099-01-01T00:00:00Z
tqdev agent task list --project demo
```

1. In Agent, open **demo** and select **Report**.
   Change **Instructions** and choose **Save**. Verify the saved text with the first command below.
2. Choose **Run saved task**.
   **Cancel run** stops a queued or running request.
   Under **Run history**, choose **Refresh** and compare the run ID, instructions and final answer or error.
3. After the run ends, choose **Reset session** and confirm. The next run starts a fresh
   conversation. Earlier instructions and answers remain in history.

```sh
tqdev agent task get 7 --project demo
tqdev agent task runs 7 --project demo
tqdev --output json agent task get-run 7 10 --project demo
```

Choose **New task** and select multiple destinations. New tasks default to disabled.
**Copy task** in Settings creates disabled copies from saved settings, each with a new ID and empty history and conversation.
Use **Retry failed destinations** for explicit rejections. If the outcome is uncertain, check the destination list before creating again.
With **Bulk edit**, select only the fields to change. **Retry visible failures** affects only failed rows in view.

Switch to a second project and verify its task list stays separate. When finished,
choose **Delete** only on the disposable task. Confirming permanently removes its history too.
See the [CLI reference](../reference/cli-reference.md#agent-tasks) for equivalent actions.

## Time and permissions

CLI creation defaults to enabled, once, at the service's current time. Use an RFC 3339
offset or `Z` for CLI timestamps. **Start time** uses the browser clock.
For a daily run at 09:00 in the service's time zone, use the following example.
The first match at or after the start is eligible. Check **Next run** after saving.

```sh
tqdev agent task create --project demo --name Daily --instruction 'List open issues' --repeat --cron-formula '0 9 * * *'
```

Cron fields are minute, hour, day of month, month and weekday. After testing,
replace `8` with the ID returned for **Daily** and disable it to suspend both
scheduled and manual runs.

```sh
tqdev agent task update 8 --project demo --enabled=false
```

Agent uses an ephemeral Codex thread with read-only sandboxing, no sandbox network
access and approval policy `never`. Its dedicated tool can read the project, list,
read, create and update issues, and list and add comments in that project.
Even a read-only sandbox therefore permits tracker changes. Review instructions before enabling.
By default, Agent runs up to 10 turns at once, with a 30-minute limit per turn.
Agent uses the model and reasoning effort configured in Codex. When starting Agent
directly, use `-model` or `-reasoning-effort` to override either setting independently.

## Check and update Tasq documentation

From the repository root, use the service URLs above and the registered `tasq` project.
Enable Orchestrator dispatch for ready issues. Agent checks for an open audit and
creates a `ready` issue only when needed. The Orchestrator worker checks the current
English and Japanese docs, makes supported corrections and reports evidence, build
and link results on the issue. A clean audit produces no diff or PR.

```sh
tqdev agent task list --project tasq
```

If no equivalent task exists, register one. The future start reserves it for manual runs.

```sh
tqdev agent task create --project tasq --name 'Check Stale Document' --started-at 2099-01-01T00:00:00Z --instruction - < scripts/dev/check-docs.txt
```

Replace `7` with the enabled task ID. Use `update` to load the template into an existing
task or refresh it after edits. This preserves its schedule. Repeat `run` for each audit.

```sh
tqdev agent task update 7 --project tasq --instruction - < scripts/dev/check-docs.txt
tqdev agent task run 7 --project tasq
tqdev agent task runs 7 --project tasq
```

Find the issue number in the run's final answer and check `tqdev comment list ISSUE_ID`
for the audit results. Agent can finish before the worker starts.

## Restart and troubleshoot

Use `tqdev service stop`, then start again and recheck ports. Only queued runs resume.
Running turns become `interrupted`. Missed schedules are recorded as skipped.
Consumed one-shots stay consumed. Check history before requesting another manual run.

- **Switch unavailable**. Check that Web’s `-agent-url` and Agent’s `-web-url` match the actual origins. Issues remain available when Agent is offline. Choose **Check again** after recovery.
- **Missing task or conflict**. Check both origins, the project key and IDs.
  Refresh before retrying. Wait for an active run to finish or cancel it before resetting.
- **Failed run**. Inspect `tqdev logs agent` and the run error. Repeat the [Codex checks](../getting-started/setup-guide.md#codex-authentication) in the Agent environment.
  If the model is unsupported,
  select one available to your account.
  For `cannot verify isolated Codex thread`, check the field named in the error.
  For `cliVersion`, compare the detected version with `codex --version` in the Agent
  environment. Codex CLI 0.179.0 or later is required. If the version is missing or
  invalid, check which app-server the Agent starts. For other fields, verify the
  expected isolation setting shown in the error before retrying.
  If a restart or disconnect removes the ephemeral thread, the next run starts
  a new conversation automatically. Run history remains available. You do not
  need to reset the session before running again.
