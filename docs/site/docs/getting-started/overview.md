---
id: overview
title: Overview
slug: /
sidebar_position: 1
---

# Overview

[Agent](../guides/agent-tasks.md) runs one-time and recurring tasks across projects. You can manage schedules and review run history in the Agent UI. If you already use Tasq, [check the upgrade steps](../guides/update-tasq.md) before installing.

Tasq is an AI coding-agent task manager for running multiple implementation tasks in parallel with Claude Code, Codex, and similar agents.

It creates an isolated workspace for each task and supports the workflow from task registration, agent execution, state management, review, and integration.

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

### Tasq architecture and the Agent service {#architecture}

Use the `tq` CLI or Web UI to register issues and their dependencies. Orchestrator polls Issue Tracker with `GET /api/v1/queue` and runs eligible issues in separate Git worktrees.

<span id="agent-service" />

[Agent](../guides/agent-tasks.md) uses the `tq` CLI to check and update issues in its project on demand or on a schedule. For example, if Agent finds that the UI needs an unfinished API, it can add the API issue as a dependency of the UI issue. Issue Tracker then keeps the `ready` UI issue pending until the dependency is satisfied.

![Tasq architecture. On the left, Agent Service checks and updates issues through the tq CLI. On the right, Orchestrator polls Issue Tracker and dispatches eligible issues to separate worktrees.](/img/tasq-architecture-en.png)

## What Tasq Provides

- Task management for implementation work.
- Isolated Git worktrees for agent execution.
- Parallel agent execution without sharing one mutable checkout.
- Review workflow support from running work to reviewed output.
- Recovery from blocked Codex runs, such as `requestApproval` waits, by using
  `codex resume <session-id>` from the Codex CLI. See
  [Recover a Blocked Session](../guides/recover-blocked-session.md).
- A local issue tracker, `tq` CLI, Web UI, and orchestration boundary for run history and workspace metadata.

## Goal

Tasq is not only about faster code generation. It is about reducing the management cost introduced by parallel AI-agent work.

It gives developers one workflow for task management, workspace isolation, and agent execution.

## Documentation Map

| Documentation | Use it when |
| --- | --- |
| [Install](install.md) | You need to install the CLI and start the local services. |
| [Agent Tutorial](agent-tutorial.md) | You want to take an agent-created plan through a Tasq issue and into a GitHub pull request. |
| [Setup Guide](setup-guide.md) | You are preparing Codex and local command permissions for repeated agent work. |
| [Concepts](concepts/overview.md) | You want to understand the architecture. |
| [Guides](../guides/workflow-configuration.md) | You need help with common operations. |
| [Reference](../reference/cli-reference.md) | You need command, API, configuration, or schema details. |
