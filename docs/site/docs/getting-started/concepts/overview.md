---
id: overview
title: Overview
sidebar_position: 1
---

# Concepts Overview

Tasq separates tracking work, executing it, and planning what comes next. [Software Factory](software-factory.md) explains how three services coordinate through issues.

- [Issue Tracker](issue-tracker.md) manages issues, dependencies, and comments.
- [Orchestrator](orchestrator.md) picks up eligible issues and runs them in isolated worktrees.
- [Agent Service](agent-service.md) runs one-time or recurring tasks to review issues and comments and plan follow-up work.

![Tasq architecture. On the left, Agent Service checks and updates issues through the tq CLI. On the right, Orchestrator polls Issue Tracker and dispatches eligible issues to separate worktrees.](/img/tasq-architecture-en.png)

## Ownership Model

Issue Tracker stores projects, issues, comments, and attachments. Changes to issue status go through Issue Tracker whether they originate in the CLI, Web UI, or Agent Service.

Orchestrator records issue runs, runner events, and workspace metadata. Agent Service keeps its own task instructions, schedules, sessions, and task run history.

## Task Dependencies

Split a large task into smaller issues and use dependencies to specify their
execution order. The issue-tracker stores and validates the dependency graph.

Only `done`, `cancelled`, and `duplicate` satisfy a dependency. A `ready` issue
is `queued` for execution if it has no dependencies or all of them are satisfied.
If even one dependency is still in `review`, `blocked`, `failed`, or any other
unsatisfied status, the dependent issue stays `pending`.

## From ready issue to execution

```mermaid
sequenceDiagram
  participant C as Client
  participant T as Issue Tracker
  participant O as Orchestrator
  C->>T: Set issue to ready
  O->>T: GET /api/v1/queue
  T-->>O: queued / pending
  Note over T,O: Dispatch queued issues only
  O->>O: Prepare worktree
  O->>O: Run agent and record events
```

## Status Boundaries

Issue status and run status are intentionally different concepts, each with a single owner: the
issue-tracker owns issue status, and the orchestrator owns run status and workspace metadata.

This split keeps the user workflow stable even as orchestration internals evolve.
It also lets a blocked Codex session be recovered from the run metadata exposed
in the Web UI without changing the issue workflow state.

See [Issue and Queue Status](https://github.com/version-1/tasq/blob/main/docs/design/status.md) for
the canonical status value lists, queue-status derivation, and standard transitions, and
[Architecture: State Ownership](https://github.com/version-1/tasq/blob/main/docs/design/architecture.md#state-ownership)
for the ownership summary.
