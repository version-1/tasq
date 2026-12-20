# ADR-0008: Inherit Codex permissions in the repository workflow

## Context

During issue #130, npm could not resolve `registry.npmjs.org`. The recorded turn had network
access disabled. Codex requested approval to retry, and Tasq blocked the issue. A later check
in the same workspace reported network access and reached npm both with and without
`--sandbox workspace-write`. The cause of the original permission difference remains unknown.

## Decision

The repository's `WORKFLOW.md` starts `codex app-server` without overriding the operator's
sandbox selection at process startup. For managed checkouts the runner still requests
`workspace-write`, restricts writable roots and carries the thread's network setting into each turn.

This supersedes only the repository launch command in
[ADR-0006](0006-run-app-server-with-workspace-write-sandbox.md). Container isolation, shared
rules and the [ADR-0005](0005-block-issues-for-app-server-approval-decisions.md) approval
handling remain unchanged. This decision does not change project settings or stored workflows.

## Consequences

Permissions can vary between hosts and containers. Before running unattended builds, check the
effective workspace write scope and registry access in the runner's environment. Removing the
flag alone guarantees neither network access nor a particular sandbox.
