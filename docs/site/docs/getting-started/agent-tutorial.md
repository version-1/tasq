---
id: agent-tutorial
title: Agent Tutorial
sidebar_position: 3
---

# Agent Tutorial

Turn a React and TypeScript TODO app plan into ten Tasq issues. Queue two of them and watch one wait while Codex builds the project scaffold. After you merge the first pull request (PR) and mark its issue done, the second issue can start without another click.

**Plan → Create issues → Queue work → Review the PR → Start the next task**

![Example Tasq board showing issues at different stages](/img/issue-board.png)

The screenshots use sample projects. Your board will show `tasq-todo` and your own issue IDs.

## Before you start

Complete [Installation](install.md). Run these checks in the environment you use to start Tasq.

```sh
tq service status
codex --version
codex login status
gh auth status
git --version
node --version
npm --version
```

- **Tasq** — All four services should be `running`. [Starting the services](install.md#services) also starts Orchestrator.
- **Agents** — Use Codex or Claude Code to plan and create issues. Orchestrator uses [an authenticated Codex CLI](../guides/codex-setup.md#codex-authentication) to implement them, even if you plan with Claude Code.
- **Development tools** — Use Git and an authenticated GitHub CLI with permission to push to your fork and open PRs. The sample uses Node.js and npm to build and test the app.

## 1. Register your fork

Fork [version-1/tasq-todo](https://github.com/version-1/tasq-todo) on GitHub. Replace `<your-account>` with your GitHub username.

```sh
git clone https://github.com/<your-account>/tasq-todo.git
cd tasq-todo
git remote get-url origin
```

Confirm that `origin` points to your fork. Tasq reads this URL and prepares a separate repository for agent work.

```sh
tq project add . --slug tasq-todo
tq project status tasq-todo
```

If you see `pending` or `cloning`, repeat only the status command until the **project** is `ready`. This means Tasq can prepare worktrees. You will mark individual **issues** ready in step 4.

## 2. Read the development plan

Open [the sample plan](https://github.com/version-1/tasq-todo/blob/main/docs/plan.md) in your clone at `docs/plan.md`. The ten tasks are labeled T1–T10. Each arrow points from a prerequisite to the task that needs it.

```mermaid
flowchart TD
  T1["T1 · Project setup"] --> T2["T2 · State logic"]
  T1 --> T10["T10 · CI"]
  T2 --> T3["T3 · Add and list"]
  T3 --> T4["T4 · Toggle"]
  T3 --> T5["T5 · Edit"]
  T3 --> T6["T6 · Delete"]
  T3 --> T7["T7 · Filter"]
  T3 --> T9["T9 · Styling"]
  T2 --> T8["T8 · localStorage"]
  T4 --> T8
  T5 --> T8
  T6 --> T8
```

T2 and T10 can run independently after T1. T8 needs T2 and the operations in T4–T6 so it can test whether changes survive a reload. The number of simultaneous runs depends on available capacity.

In the `tasq-todo` directory, ask Codex or Claude Code to review the plan in plan mode.

```text
Read docs/plan.md. List T1–T10 with their direct dependencies and acceptance criteria.
Do not edit files, create issues, or start implementation yet.
```

## 3. Create ten issues

Compare the proposed dependencies with the diagram. Once you approve the plan, leave plan mode and send this request in a session that can run commands. The [`tasq-cli` skill](../guides/tasq-tools.md) is optional.

```text
Use tq issue list --project tasq-todo to check for existing tasks. Avoid duplicates.
Use tq issue create --project tasq-todo --status backlog for T1–T10 in docs/plan.md.
Prefix each title with its task label. Include scope and acceptance criteria in the description.
Create prerequisites first. Pass their actual Tasq IDs to --dependency, separated by commas.
In each description, specify my fork’s main branch as the PR target. Do not implement or mark issues ready.
Report each task label, issue ID, and dependency IDs.
```

For example, if T1 received ID `101`, the agent could create T2 like this. **Skip this command if the agent already created T2.**

```sh
tq issue create --project tasq-todo --status backlog \
  --title "T2: Todo state logic" --dependency 101 \
  --description "Implement T2 from docs/plan.md with unit tests. Open a PR against main in this fork."
```

Check that all ten tasks are in `backlog`. Note the actual IDs of T1 and T2. The examples below use `101` and `102` respectively. **Replace these numbers with your IDs before running any command.**

```sh
tq issue list --project tasq-todo
```

## 4. Queue T2, then T1

Check the effective prompt and hooks, then open the board. Review [agent permissions](../guides/codex-permissions.md#minimal-codex-permissions) and [check the commands your rules allow](../guides/codex-permissions.md#verify-command-permission-coverage). The agent will edit files, run tests, push a branch, and open a PR in your fork.

```sh
tq project settings --project tasq-todo
tq web
```

Select **tasq-todo** and open **Dependencies**. Confirm that T2 depends on T1 and that T1 has no prerequisites. You can also check **Dependencies** in the issue details. Fix any missing dependency before continuing.

![Example issue details with status and dependencies on the right and Activity above the description](/img/issue-detail.png)

On **Board**, select **Ready** on T2 first. It should wait for T1. Now select **Ready** on T1. Leave the other eight issues in `backlog`. To use the CLI instead, run the equivalent commands in order.

```sh
tq issue ready 102
tq issue ready 101
```

## 5. Follow the first run

Orchestrator picks up T1 and prepares an isolated Git worktree. Open T1 and use **Activity** to follow the run. Check the comments for progress, test results, and the PR link.

| Stage | T1 | T2 |
| --- | --- | --- |
| Both queued | `ready` | `ready` |
| Codex builds the scaffold | `in_progress` | `ready` |
| First PR awaits review | `review` | `ready` |
| Next run starts | `done` | `in_progress` |

A PR in `review` still holds up T2. Tasq considers a dependency satisfied when its issue is `done`, `cancelled`, or `duplicate`. For this exercise, finish T1 by merging its PR and marking it done.

## 6. Merge the PR and watch T2 start

1. Open the PR from T1. Check that the base is **your fork’s main branch**. Review the changes and test results against the T1 criteria in `docs/plan.md`.
2. Merge the PR on GitHub. Confirm that GitHub shows **Merged**.
3. If T1 is still in `review`, mark it `done` in Tasq. The approval command updates the issue only. It does not merge the PR.

```sh
tq issue approve 101
```

Return to the board. On a subsequent poll, Orchestrator can start T2 when a slot is available. **T2 moving to `in_progress` without another Ready action is the goal.** To finish the second PR, repeat the same review and merge steps using T2’s ID.

## Next steps

- [Register your own project](../guides/project-management.md) and adapt the [workflow settings](../guides/workflow-configuration.md).
- Explore [Auto OK](concepts/issue-tracker.md) for blocked runs and [Auto Merge](../guides/web-ui-operations.md#auto-merge) for reviewed work.
- Learn how [Software Factory](concepts/software-factory.md) and [Agent Service](concepts/agent-service.md) connect recurring tasks to issue creation.

## Troubleshooting

- **Project preparation failed** — Read the reason in `tq project status tasq-todo`. Check access to the registered remote, resolve the error, then run `tq project retry tasq-todo`.
- **An issue stays ready** — Check its dependencies first. If T1 has merged, confirm its Tasq status is `done`. Check `tq service status` and `tq logs orchestrator` for startup or workspace errors.
- **A run is blocked** — Read the latest blocker comment. Before resuming manually, check Auto OK and the current run in Activity. Follow [Recover a Blocked Session](../guides/recover-blocked-session.md).
- **No PR appears** — Check the handoff comment and your fork’s open PRs before retrying. Verify `gh auth status`, push access, and [command permissions](../guides/codex-permissions.md#verify-command-permission-coverage) for the agent.
