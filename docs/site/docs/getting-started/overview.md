---
id: overview
title: Overview
slug: /
sidebar_position: 1
---

# Overview

Tasq is a local task manager for AI coding agents. Use Claude Code, Codex, or other agents to work on multiple issues in parallel. Track each issue from assignment to pull request on one Kanban board.

Already using Tasq? [Check the upgrade steps](../guides/update-tasq.md) before installing a new version.

<video src="/tasq/video/tasq-intro-en.mp4" poster="/tasq/img/tasq-intro-en.png" controls playsInline preload="metadata" width="100%">
  <a href="/tasq/video/tasq-intro-en.mp4">Watch the Tasq introduction video.</a>
</video>

## Problem

When several AI agents write code in parallel, keeping their work moving can take more time than writing the code itself.

- **Tracking progress.** You switch between terminals to find out who is working on what, which tasks are stuck, and which changes need review.
- **Coordinating dependencies.** If the UI depends on a new API, you have to watch for the API change to land and then start the UI task.
- **Preparing workspaces.** Sharing a checkout risks conflicting edits. Separate checkouts mean repeating setup steps for each task.
- **Waiting for input.** A question can leave an agent idle. Even after implementation, someone still has to open the pull request (PR), monitor checks, and merge it.

## Solution

Tasq uses issues to coordinate parallel work from assignment through merge.

- **Follow progress on one board.** The Kanban board reflects issue status changes as agents work. You can see what is in progress, blocked, or ready for review.
- **Set the order once.** Make the UI issue depend on the API issue. Even if both are `ready`, Tasq keeps the UI issue pending until its dependency is satisfied. Independent issues can run in parallel.
- **Automate setup.** Tasq gives each task its own Git worktree. Configure the `after_create` hook to install dependencies when Tasq creates the worktree.
- **Choose what to automate.** Agents can open PRs. For a blocked issue where an `ok` reply is appropriate, [Auto OK](../guides/recover-blocked-session.md) sends that reply to resume work. For a PR in review, [Auto Merge](../guides/web-ui-operations.md#auto-merge) asks the agent to merge once required checks and approvals pass.

## Software Factory {#software-factory}

<span id="architecture" />

The [Software Factory](concepts/software-factory.md) model connects two loops in Tasq. One delivers changes. The other uses the results to decide what to work on next.

- **Inner Loop — implement a change.** Orchestrator picks up eligible issues. Coding agents implement changes, run tests, and open PRs in isolated Git worktrees.
- **Outer Loop — decide what comes next.** [Agent Service](concepts/agent-service.md) checks issues and comments when a task runs. It can create follow-up issues or revise dependencies according to your instructions.

<span id="agent-service" />

Issue Tracker connects the loops. For example, a coding agent can report a failing integration test in a comment. On the next scheduled run, Agent can read the comment and propose a fix as a new issue.

![Tasq architecture. On the left, Agent Service checks and updates issues through the tq CLI. On the right, Orchestrator polls Issue Tracker and dispatches eligible issues to separate worktrees.](/img/tasq-architecture-en.png)

## Use Cases {#use-cases}

| Use case | Example |
| --- | --- |
| Large features | Split a search feature into indexing, API, and UI issues. Run indexing and UI work in parallel, then start integration tests once all three are complete. |
| Autonomous development | Ask an agent to open a PR. Enable Auto OK for routine pauses where an `ok` reply is enough. Use Auto Merge to merge the PR once required checks and approvals pass. |
| Supervision | Each morning, summarize blocked issues that need a decision from a person before work can resume. |
| Quality management | Read test results in issue comments and propose regression tests for missed cases. |
| Continuous maintenance | Schedule issues for dependency security checks, checks for duplicate code, and documentation audits. |
| Continuous improvement | Collect recurring feedback from past reviews and suggest additions to the team's checklist. |

See [Agent Service examples](concepts/agent-service.md#scope) for planning, tracking blocked work, and scheduling maintenance without duplicating open issues.

## Documentation Map

| I want to… | Guide |
| --- | --- |
| Install the CLI and start local services | [Install](install.md) |
| Turn a plan into issues and open a GitHub PR | [Agent Tutorial](agent-tutorial.md) |
| Register, sync or migrate a repository | [Manage Projects](../guides/project-management.md) |
| Install agent skills | [Set Up Tasq Tools](../guides/tasq-tools.md) |
| Sign in to Codex | [Set Up Codex](../guides/codex-setup.md) |
| Check sandbox access and command rules | [Configure Codex Permissions](../guides/codex-permissions.md) |
| Understand how Tasq works | [Concepts](concepts/overview.md) |
| Customize a project's workflow | [Workflow Configuration](../guides/workflow-configuration.md) |
| Set up one-time or recurring tasks | [Agent Tasks](../guides/agent-tasks.md) |
| Look up a command | [CLI Reference](../reference/cli-reference.md) |
