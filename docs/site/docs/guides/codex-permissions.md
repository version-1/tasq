---
id: codex-permissions
title: Configure Codex Permissions
---

# Configure Codex Permissions

Check where Codex can write and which commands it can run before queuing work. Use trusted repositories and hooks. Keep changes to credentials, Git history, remote repositories and system settings subject to review.

## Managed worktrees {#minimal-codex-permissions}

For [managed projects](project-management.md), Orchestrator sets the sandbox for each run. For example, project `demo` uses the following paths under the home shown by `tq config`.

| Path | Purpose |
| --- | --- |
| `projects/demo/repo.git` | Shared Git objects and refs |
| `projects/demo/worktrees/issue-<id>` | Files for this issue |

Limit writes to the issue worktree, required Git metadata, and approved caches. Keep other worktrees, service databases and your original checkout outside the write scope.

## Running Codex directly

When running Codex outside Tasq, check your own sandbox and approval policy. For example, these settings in `~/.codex/config.toml` restrict writes to the workspace and allow approval requests.

```toml
sandbox_mode = "workspace-write"
approval_policy = "on-request"
```

A linked worktree may point to Git metadata outside its directory. Check `git rev-parse --git-common-dir` before granting additional access. Allow only the specific metadata or cache paths required by your tools.

## Check a command rule

[Codex Rules](https://developers.openai.com/codex/rules) match command prefixes. For example, to allow status checks, add the following rule to your chosen Rules file. A user-level rule can affect other projects.

```python
prefix_rule(
    pattern = ["git", "status"],
    decision = "allow",
    match = ["git status --short"],
)
```

Check the decision against the file you edited. Restart Codex to load changes.

```sh
codex execpolicy check --pretty \
  --rules "${CODEX_HOME:-$HOME/.codex}/rules/default.rules" \
  -- git status --short
```

## Check the full workflow {#verify-command-permission-coverage}

Install [Tasq Tools](tasq-tools.md) and ask Codex to run `tasq-permission-check` against your Rules file. It checks example commands without creating issues, commits or PRs. To run the check yourself, use the **Tasq source repository** with Codex CLI and `jq` on your PATH. Adjust the Rules path if necessary.

```sh
bash .agents/skills/tasq-permission-check/scripts/check-execpolicy.sh \
  --rules "${CODEX_HOME:-$HOME/.codex}/rules/default.rules"
```

`PASS` means the selected file allows that command. A `GAP` means the check found no allow decision. Keep approval prompts for sensitive operations. Add only the rules you need and repeat the check before [running longer tasks](codex-autonomy-setup.md).
