---
id: web-ui-operations
title: Web UI Operations
sidebar_position: 2
---

# Web UI Operations

[Start all four services](../getting-started/install.md#services) and check their ports with `tq service status`. Run `tq web` to open the current address. An old bookmark may point to another service.

## Auto Merge {#auto-merge}

On an **In Review** card, open **…**. **Auto Merge** replaces **Auto OK** here.
You need a running Orchestrator, a resumable session, no queued or running task and a GitHub PR registered as the issue’s `pull_request` artifact. Hover over or focus a disabled control to see the reason.

Turning it on requests one merge immediately. The agent can mark a draft ready, fix conflicts and CI failures, push changes and merge once required checks and approvals pass.

- **Auto Merge Pending** — switch it off or select **Cancel**.
- **Auto Merging** — select **Stop**. Wait while **Stopping** is shown. A request already sent to GitHub cannot be withdrawn.
- **Merge result unverified** — select **Open PR** and check GitHub before retrying.

Use `tq issue auto-merge <id>` to start from the CLI. Append `--status` to inspect or `--stop` to cancel or stop.

## Troubleshooting

If Web fails to start, check `tq service status` and `tq logs web`. For pending migrations, wait for active runs to finish, stop services with `tq service stop` and repeat the [startup steps](../getting-started/install.md#services).

If Web opens but issues are missing, check `tq logs issue-tracker`, confirm the project is registered and compare the results of `tq issue list --project <key>`.
