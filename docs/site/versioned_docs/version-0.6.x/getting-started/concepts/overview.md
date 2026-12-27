---
id: overview
title: Overview
sidebar_position: 1
---

# Concepts Overview

Tasq separates task state, agent execution state, and workspace metadata so
multiple AI coding-agent tasks can run in parallel without sharing one mutable
checkout.

The issue-tracker owns what users and agents are working on. The orchestrator
owns how agent runs, workspaces, and runtime events are recorded. The `tq` CLI
and Web UI sit on top of those services so both humans and agents can use the
same local source of truth.

![Tasq concepts overview](/img/concepts-overview.svg)

## Ownership Model

The issue-tracker is the user-facing source of truth for projects, issues,
comments, attachments, and board summaries. Clients such as `tq`, agent CLI
guides, and the Web UI read and mutate that state through the issue-tracker
API.

The orchestrator is the runtime source of truth for runs, runner events, and
workspace metadata. It prepares isolated workspaces for executable tasks and
records enough runtime state to inspect what happened. It does not directly
change issue status. When a task status changes, the change still goes through
the issue-tracker.

## Task Dependencies

Split a large task into smaller issues and use dependencies to specify their
execution order. The issue-tracker stores and validates the dependency graph.

Only `done`, `cancelled`, and `duplicate` satisfy a dependency. A `ready` issue
is `queued` for execution if it has no dependencies or all of them are satisfied.
If even one dependency is still in `review`, `blocked`, `failed`, or any other
unsatisfied status, the dependent issue stays `pending`.

## Client Flow

```mermaid
flowchart LR
  CLI[tq CLI] --> Tracker[Issue Tracker API]
  Web[Web UI] --> Tracker
  Tracker --> IssueDB[(issues.sqlite)]
  Tracker --> Attachments[$TQ_HOME attachments]
  Tracker -. ready tasks .-> Orchestrator[Orchestrator API]
  Orchestrator[Orchestrator API] --> RunDB[(orchestrator.sqlite)]
  Orchestrator --> Workspaces[Isolated workspaces]
  Workspaces --> Agents[AI coding agents]
  Web -. runtime views .-> Orchestrator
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
