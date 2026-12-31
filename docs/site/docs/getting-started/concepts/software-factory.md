---
id: software-factory
title: Software Factory
---

# Software Factory

A team shipping a search feature needs to answer two questions. How do we implement the search API? Once it works, what should we tackle next?

In Tasq, **Software Factory** describes a way to organize those decisions around two loops. The **Inner Loop** delivers a change. The **Outer Loop** uses the results to decide what work to propose, revise, or leave alone.

## How the loops connect {#loops}

```mermaid
flowchart TB
  A["Outer Loop<br/>Agent Service"] -->|Create or update issues| T["Issue Tracker"]
  T -->|Status and comments| A
  T -->|Eligible issues| B["Inner Loop<br/>Orchestrator<br/>Coding agents"]
  B -->|Results and PR links| T
```

[Issue Tracker](issue-tracker.md) connects the loops. Its issues hold the plan, dependencies, progress, and evidence of completed work. The arrows show how information flows. [Orchestrator](orchestrator.md) polls the queue, and [Agent Service](agent-service.md) checks the project when a task runs.

## From a search API to a follow-up issue {#example}

1. **Plan the work.** Give Agent Service an epic describing the search feature. Ask it to propose separate issues for the API, the UI, and an integration test. Make the test depend on both implementations.
2. **Run independent tasks.** Mark the implementation issues `ready`. With dispatch enabled and capacity available, Orchestrator can run them in parallel in separate Git worktrees. The test can be `ready` but still wait while the API is in review.
3. **Record the result.** Once both implementations are done, the test becomes eligible. Suppose the coding agent discovers that an empty search returns an error. Ask it to record the failing example in a comment.
4. **Decide what comes next.** On its next scheduled run, Agent Service can read that comment, check for an existing issue, and propose a fix in `backlog`. If someone is already working on it, Agent can add the example to that issue instead.

## Where people make decisions {#control}

You choose the goals, which changes need review, and when work can start. For a new task, ask Agent Service to report its findings first. Then let it create issues in `backlog` for review. For well-defined work, you can allow it to create `ready` issues with explicit completion criteria.

These choices are separate from PR approval. [Auto Merge](../../guides/web-ui-operations.md#auto-merge) still requires the repository's checks and approvals.

See [Agent Service](agent-service.md) for examples of planning, supervision, and recurring maintenance.
