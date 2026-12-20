---
id: workflow-configuration
title: Workflow Configuration
sidebar_position: 1
---

# Workflow Configuration

Managed projects resolve each field from built-in defaults, global DB settings and then project overrides. Changes apply to subsequent dispatches. Running agents keep their initial settings.

```sh
tqdev project settings --global
tqdev project settings --project demo
tqdev project settings --project demo --patch '{"before_run":"./scripts/prepare","hook_timeout_ms":30000}'
```

Use `null` to restore inheritance and an empty string to disable a hook. Both global and project concurrency limits apply.

## Hooks

Hooks run in the issue checkout with a minimal environment. Prepare required variables in each script. Shell exports do not persist across processes. Hooks require Seatbelt on macOS or Bubblewrap on Linux.

- `after_create` runs on creation and recreation. Failed initialization retries in the same checkout. Reusing an initialized checkout skips this hook.
- `before_run` also runs on resume. Failure postpones launch for retry on a later poll.
- Failures in `after_run` and in `before_remove` during retention cleanup or manual purge produce warnings. Tasq rechecks local changes before deletion.
- Timeouts follow the same failure rules. Make scripts safe to retry.

## Legacy settings

Tasq no longer generates, reads or synchronizes `WORKFLOW.md` automatically. Registration leaves `.gitignore` and `AGENTS.md` untouched. Agents can still follow existing `AGENTS.md` instructions. Legacy settings remain in the DB for migration and can be inspected with `tqdev workflow show --project demo`. Unmigrated projects are excluded from dispatch.
