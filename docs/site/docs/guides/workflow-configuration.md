---
id: workflow-configuration
title: Workflow Configuration
sidebar_position: 1
---

# Workflow Configuration

Tasq uses the project's `WORKFLOW.md` when present. If the file is absent, Tasq can use a stored project override. Changes apply to future dispatches. Running agents keep their initial settings.

## Hooks

Add a `hooks` section to the YAML front matter of `WORKFLOW.md`. This example runs `echo` before each agent attempt and sets a 30-second limit for each hook.

```yaml
hooks:
  before_run: echo "Preparing workspace"
  timeout_ms: 30000
```

Tasq runs each hook with `bash -lc` in the issue workspace. `hooks.timeout_ms` defaults to 60,000 milliseconds and must be a positive integer. Zero and negative values fail configuration validation.

A timeout has the same effect as a script failure.

| Hook | When it runs | On failure or timeout |
| --- | --- | --- |
| `after_create` | Only when Tasq creates a new workspace | Tasq aborts creation and removes the partially created workspace directory. |
| `before_run` | Before each agent attempt | Tasq aborts the current attempt before launching the agent. |
| `after_run` | After each agent attempt | Tasq logs a warning and leaves the attempt result unchanged. |
| `before_remove` | Before deletion if the workspace directory exists | Tasq logs a warning and continues cleanup. |
