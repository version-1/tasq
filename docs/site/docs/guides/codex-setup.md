---
id: codex-setup
title: Set Up Codex
---

# Set Up Codex

Orchestrator runs Codex for issue work. Agent Service also uses Codex for scheduled tasks. Authenticate as the user who starts the services.

## Install the CLI

Follow the [Codex CLI installation instructions](https://developers.openai.com/codex/cli/) and make sure `codex` is on the service user's `PATH`. Scheduled tasks require **Codex CLI 0.179.0 or later**.

```sh
command -v codex
codex --version
```

## Sign in and verify {#codex-authentication}

Use the same `CODEX_HOME` as the services (default `$HOME/.codex`). Run `codex login status`. If signed out, run the following commands.

```sh
codex login
codex login status
```

The services reuse this login. There is no need to copy credentials. If you changed `PATH` or `CODEX_HOME`, wait for active work to finish, then restart with `tq service stop` and `tq service start`. For other sign-in methods, see [Codex authentication](https://developers.openai.com/codex/auth).

GitHub uses a separate login. Before creating PRs, check `gh auth status`. Review [Codex permissions](codex-permissions.md), then try the [Agent Tutorial](../getting-started/agent-tutorial.md) or [schedule an Agent task](agent-tasks.md).
