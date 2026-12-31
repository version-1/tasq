---
id: tasq-tools
title: Set Up Tasq Tools
---

# Set Up Tasq Tools

Tasq Tools is an optional plugin for Codex and Claude Code. It bundles three skills. To operate on live issues, [install the tq CLI](../getting-started/install.md) and [register your project](project-management.md) separately.

| Skill | When to use it |
| --- | --- |
| `tasq-cli` | Look up commands for issues, comments, status changes and services. |
| `tasq-issue-planning` | Split requirements into tasks, define dependencies and create issues on request. |
| `tasq-permission-check` | Check a Codex Rules file with `codex execpolicy check` and `jq`. |

## Install from GitHub

Install Git and your client CLI. Choose one command below. If the `tasq` marketplace already exists, verify that it points to `version-1/tasq` and use [the refresh commands](#refresh) instead.

**Codex**

```sh
codex plugin marketplace add https://github.com/version-1/tasq.git --ref main && codex plugin add tasq-tools@tasq
```

**Claude Code**

```sh
claude plugin marketplace add https://github.com/version-1/tasq.git && claude plugin install tasq-tools@tasq
```

## Verify the installation

Check that `tasq-tools@tasq` is enabled with `codex plugin list --json` or `claude plugin list`. Start a new session and try this request.

> Use tasq-issue-planning to draft issues for order search. Show dependencies without registering any issues.

Installation leaves command permissions unchanged. See [Codex permissions](codex-permissions.md#verify-command-permission-coverage) to check them.

## Install from an existing marketplace {#refresh}

**Codex**

```sh
codex plugin marketplace upgrade tasq && codex plugin add tasq-tools@tasq
```

**Claude Code**

```sh
claude plugin marketplace update tasq && claude plugin install tasq-tools@tasq
```
