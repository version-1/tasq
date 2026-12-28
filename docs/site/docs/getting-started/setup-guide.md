---
id: setup-guide
title: Setup Guide
sidebar_position: 4
---

# Setup Guide

This guide covers the minimum local setup outside `tq` that Tasq expects before
you run Codex-backed agent work repeatedly.

Keep these settings scoped to trusted local projects. Avoid granting broad global permissions for commands that can change Git history, remote state, credentials, or system configuration.

## Codex Authentication {#codex-authentication}

For scheduled Agent tasks, install Codex CLI **0.179.0 or later** on `PATH`.
Run `codex --version` and `codex login status` as the user who starts Agent, with the same `CODEX_HOME` (default `$HOME/.codex`).

If signed out, run `codex login` and check again. Agent reuses this login without a credential copy. Restart Agent after changing its environment. GitHub authentication is separate. See [Codex authentication](https://developers.openai.com/codex/auth) for login options.

## Agent-Friendly `tq` Usage

The `tq` command is often used by agents such as Codex and Claude Code rather
than by a human typing every command directly. Install Tasq so the `tq` command
is available on `PATH`, then install or expose the `tasq-cli` agent guide in the
agent environment.

With `tasq-cli` available, agents have a compact reference for common `tq`
commands, issue lookup, comments, status transitions, and service operations.
That reduces ambiguity when an agent needs to inspect a task, update progress,
or add a note before handing work back.

For the shortest Tasq install path, see [Install](./install). For command
behavior and API resolution details, see [tq CLI](./concepts/tq-cli).

## Register a managed project

The examples use the development profile. Check `tqdev config` before making changes. The default homes are `~/.tasq-dev` for `tqdev` and `~/.tasq` for `tq`. Keep their `TQ_HOME`, API endpoints and global `managed_root` separate. An explicit override can point both clients at the same data.

Follow [Agent tasks](../guides/agent-tasks.md) to start the four services for that profile. Ensure the Orchestrator account can fetch via SSH or HTTPS without a prompt. Keep credentials in the host agent or credential helper. Never include a token in the URL.

```sh
tqdev project add git@example.org:team/demo.git --slug demo --base main
tqdev project status demo
```

Replace the URL and branch with your own. Alternatively, run `tqdev project add .` inside a checkout. Tasq reads only its `origin`. The slug defaults to the repository name and cannot be changed later. Omit `--base` for the remote default branch.

Follow `pending` → `cloning` → `ready` with `project status`. Only ready projects run issues. On `failed`, inspect the reason, fix access and run `tqdev project retry demo`. In Web UI builds with managed project controls, enter the Git URL in Add Project and use project settings to check status or retry.

## Migrate an existing project

Stop legacy workers first. On the host with the original checkout, replace `legacy` with its key. Run the first command alone and review the warnings before continuing.

```sh
tqdev project migrate --dry-run --project legacy
tqdev project migrate --project legacy
tqdev project status legacy
tqdev issue list --project legacy
```

Check IDs, issues, comments and history against the original records. Migration imports only stored DB workflow settings and reports unsupported fields. It leaves old worktrees intact. Save and push any work you need separately. Uncommitted and unpushed changes are not copied. Fix missing origins and repeat migration, or use `project retry` for a failed clone.

<a id="minimal-codex-permissions"></a>

## Minimal Codex Permissions

The Orchestrator creates `projects/demo/repo.git` and `projects/demo/worktrees/issue-<id>` under the profile home by default. It grants writes to the issue worktree, required Git metadata and approved caches. Keep sibling worktrees, service databases and the original checkout outside write grants. Git refs and objects are shared, so use trusted repositories and hooks.

Keep repository instructions in `AGENTS.md`. Managed runs ignore `WORKFLOW.md`. Settings inherit by field from defaults through global settings to project overrides. Use `null` to restore inheritance. See [Workflow Configuration](../guides/workflow-configuration) for hook failures and retries.

```sh
tqdev project settings --global
tqdev project settings --project demo --patch '{"max_concurrent_agents":2}'
tqdev project sync demo
```

Sync fetches new refs. Resuming an issue reuses its existing worktree without rebasing. `tqdev project remove demo` archives a **managed** project and `tqdev project restore demo` prepares it again. Legacy removal deletes data. Only use `tqdev project purge demo` on an archived project when you intend to permanently delete its local data and history. Dirty or unpushed work blocks deletion. Check status after the request. The remote stays intact.

<a id="verify-command-permission-coverage"></a>

## Verify Command Permission Coverage

Before autonomous work, use the repository's `tasq-permission-check` skill to
check the Tasq lifecycle commands against the Rules file you configured. It
uses `codex execpolicy check` and does not run the listed lifecycle commands,
so it finds missing Rules without creating projects, issues, commits, or pull
requests.

Install the skill from the Tasq repository if it is not already available to
your agent:

```sh
python "${CODEX_HOME:-$HOME/.codex}/skills/.system/skill-installer/scripts/install-skill-from-github.py" \
  --repo version-1/tasq \
  --path .agents/skills/tasq-permission-check
```

Then ask Codex to run `tasq-permission-check` for the Rules file used by your
project. For a direct check in a Tasq checkout, run:

```sh
bash .agents/skills/tasq-permission-check/scripts/check-execpolicy.sh \
  --rules codex/rules/tasq-dev.rules
```

Every result other than `allow` is a permission gap. Add only the narrow Rule
needed for that command, then run the check again. See the
[skill instructions](https://github.com/version-1/tasq/blob/main/.agents/skills/tasq-permission-check/SKILL.md)
for the lifecycle command list and reporting format.
