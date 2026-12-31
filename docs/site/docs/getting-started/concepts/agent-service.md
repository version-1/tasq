---
id: agent-service
title: Agent Service
---

# Agent Service

Agent Service runs the **Outer Loop** of a [Software Factory](software-factory.md). You give it a goal and a schedule. It reads issues and comments in a project, then reports what it found or updates the plan according to your instructions.

## Tasks and issues {#tasks}

A **task** tells Agent what to check and when. For example, every morning it could look for blocked issues and summarize what each one needs. The scheduler supports one-time and recurring runs. You can also run an enabled task manually.

An **issue** describes a piece of work. One task run might create several issues, update an existing one, or produce a report without changing any issues. A successful task run means Agent finished its instructions. Implementation may still be waiting on the board.

## What Agent can do {#scope}

Agent uses a restricted set of `tq` CLI operations for the task's project. It can read project details, list and read issues, create or update issues and their dependencies, and read or add comments. These operations can change the board even though the Codex sandbox is read-only.

For work that requires inspecting a repository, running tests, or editing files, have Agent create an issue. [Orchestrator](orchestrator.md) picks up eligible issues and starts a coding agent in a separate worktree.

| Goal | Example instruction for Agent |
| --- | --- |
| Planning | Break an epic into issues with completion criteria and dependencies. Leave them in `backlog` for review. |
| Supervision | Summarize blocked issues and identify the decision each one needs from the latest comments. |
| Quality management | Check test reports in issue comments. Propose a regression test for each uncovered case. |
| Continuous maintenance | Open a weekly documentation check only if no matching issue is still open. |
| Continuous improvement | Look for recurring review feedback in completed issues and propose a change to the team's checklist. |

## Continuous maintenance {#continuous-maintenance}

Suppose a documentation fix is still in review when the next weekly check runs. To avoid duplicate work, include the decision rule in the scheduled task.

> Look for an unfinished installation guide check, including issues in review or blocked. If one exists, report its number and stop. If you cannot verify this, report why and skip creation. Otherwise, create one issue in `backlog`. Ask the coding agent to compare the guide with CLI help, report the results, and open a PR only if changes are needed.

You can use the same pattern to request dependency security checks or a review of duplicated code. Specify what to check, what evidence to report, and when to propose a change.

Start with [a manual run in the Agent UI](../../guides/agent-tasks.md). Check the run history for Agent's decision and the issue number. Review the issue on the Kanban board and move it to `ready` when you want work to begin. With dispatch enabled, Orchestrator can pick it up once the dependencies are satisfied.
