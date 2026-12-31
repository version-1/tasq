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

AI coding agents make it possible to work on multiple implementation tasks at the same time. The bottleneck moves from writing code to managing parallel work.

### Human Context Switching

Agents can run in parallel, but humans still need to track which tasks were assigned, which agents are running, how far each task has progressed, and what should be reviewed next.

### Workspace Conflicts

Running multiple agents in one repository checkout can create branch switching issues, unfinished-change conflicts, and overlapping file edits.

### Repeated Setup Work

Each agent task often needs the same preparation steps: create a branch, create a worktree, verify dependencies, and run the right setup commands.

## Solution

Tasq manages executable tasks as a queue and creates agent-ready workspaces for tasks that are ready to run.

![Tasq agent issue flow](/img/agent-issue-flow.png)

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
