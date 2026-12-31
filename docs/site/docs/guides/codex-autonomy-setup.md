---
id: codex-autonomy-setup
title: Run Codex Autonomously
---

# Run Codex Autonomously

Start with one small issue. Check [Codex authentication](codex-setup.md) and [command permissions](codex-permissions.md) first. Use the first run to decide what Codex can repeat on its own and where it should wait for you.

## 1. Record the repository rules

Put repeatable instructions in `AGENTS.md`. For managed runs, configure the prompt and hooks in [Workflow Configuration](workflow-configuration.md). Managed runs ignore `WORKFLOW.md`.

- Specify the base branch, branch naming conventions, commit and PR requirements.
- List the test and build commands for each area, including any required documentation updates.
- Identify actions that need approval and what to report when work stops. Link to detailed procedures from the repository.

## 2. Define the handoff

Describe the expected result, the files in scope, what must stay unchanged, and whether the agent should commit, push or open a PR. For example, try this issue in a documentation repository.

> Fix the broken link in both languages. Leave the application code unchanged. Build the docs, open a PR against develop, and post the PR URL and build result on the issue. If the destination is unclear, ask before changing the link.

## 3. Review the first run

Mark the issue **Ready** and follow **Activity** and comments in the Web UI. If a run stops, inspect the command, working directory and expected effects before granting approval. Keep destructive operations, history rewrites, credentials and unexpected remote writes under human review.

For a `blocked` run, [check the session before resuming](recover-blocked-session.md). Once the workflow is predictable, consider [Auto OK](../getting-started/concepts/issue-tracker.md) for suitable interruptions or request [Auto Merge](web-ui-operations.md#auto-merge) for a specific PR.
