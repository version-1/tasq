---
id: workflow-configuration
title: Workflow Configuration
sidebar_position: 1
---

# Workflow Configuration

## Which workflow applies?

At each dispatch, Tasq selects the first available workflow for the issue's project. It does not merge sources.

1. `file` — `WORKFLOW.md` at the root of the registered repository.
2. `db` — the project override saved in the database.
3. `global` — `WORKFLOW.md` in the Tasq home directory (default `~/.tasq/WORKFLOW.md`, or `$TQ_HOME/WORKFLOW.md` if set).

Changes to the selected workflow take effect at the next dispatch. Running agents keep their original settings.

## Configure a repository

Save this example as `WORKFLOW.md` in the repository root. The YAML between the two `---` lines configures the hooks. The Markdown below it is the agent's prompt template.

```yaml
---
hooks:
  before_run: |
    echo "Preparing workspace"
  timeout_ms: 30000
---
Work on issue {{ issue.id }}: {{ issue.title }}.
Run the relevant tests and summarize the results.
```

Before each attempt, Tasq prints `Preparing workspace` in the issue workspace. The timeout is 30 seconds per hook. If `before_run` fails or times out, Tasq aborts that attempt. Tasq fills in the issue ID and title when rendering the prompt.

Replace `demo` with your project key and check the selected workflow.

```sh
tq workflow show --project demo
```

Expect `# Source: file` with the path to the repository file, followed by its contents.

## Save a project override

If the repository has no `WORKFLOW.md`, save the example as `local-workflow.md` and run these commands.

```sh
tq workflow add --project demo --file local-workflow.md
tq workflow show --project demo
```

The output starts with `# Source: db`. If you later add a repository `WORKFLOW.md`, it takes precedence. To remove the saved override, run `tq workflow remove --project demo`. With no repository file, `workflow show` then reports `# Source: global` if the home file exists, or `workflow not found` if it is missing.

## Hook execution and failures

Tasq runs each hook with `bash -lc` in the issue workspace. `hooks.timeout_ms` defaults to 60,000 milliseconds and must be a positive integer. Zero and negative values fail configuration validation.

A timeout has the same effect as a script failure.

| Hook | When it runs | On failure or timeout |
| --- | --- | --- |
| `after_create` | Only when Tasq creates a new workspace | Tasq aborts creation and removes the partially created workspace directory. |
| `before_run` | Before each agent attempt | Tasq aborts the current attempt before launching the agent. |
| `after_run` | After each agent attempt | Tasq logs a warning and leaves the attempt result unchanged. |
| `before_remove` | Before deletion if the workspace directory exists | Tasq logs a warning and continues cleanup. |
