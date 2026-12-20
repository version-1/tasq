# Tasq Tools

[日本語](README.ja.md)

Install three skills together with one plugin. The existing TQ Factory plugin is optional.

| Skill | Purpose |
| --- | --- |
| `tasq-cli` | Look up tracker commands, flags and workflows. |
| `tasq-permission-check` | Check a Codex Rules file with `codex execpolicy check` and `jq`. |
| `tasq-issue-planning` | Split requirements into independently reviewable issues and create them on request. |

## Install from GitHub

Install Git and your client's CLI first. These commands apply once the release containing Tasq Tools is on `main`. If you already registered `tasq` from this source, use the refresh steps below. Check the source first if a different marketplace uses that name.

**Codex**

```sh
codex plugin marketplace add https://github.com/version-1/tasq.git --ref main && codex plugin add tasq-tools@tasq
```

**Claude Code**

```sh
claude plugin marketplace add https://github.com/version-1/tasq.git && claude plugin install tasq-tools@tasq
```

## Add from an existing marketplace

**Codex**

```sh
codex plugin marketplace upgrade tasq && codex plugin add tasq-tools@tasq
```

**Claude Code**

```sh
claude plugin marketplace update tasq && claude plugin install tasq-tools@tasq
```

Verify that `tasq-tools@tasq` is enabled with `codex plugin list --json` or `claude plugin list`.

Start a new session and ask “Use tasq-issue-planning to draft issues for order search without registering them.” Live tracker operations require a separate `tq` installation and a reachable project. Installation leaves command permissions unchanged.

## Maintain the bundle

Edit the originals in `.agents/skills`. The planner is named `tq-issue-planning` there. Stage new resources, then run `python3 scripts/sync-tasq-tools.py` from the repository root. Commit the generated files alongside the originals. CI runs the same command with `--check`. Keep all three plugin manifest versions in sync when releasing updates.
