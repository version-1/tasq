# Managed Project

This is the target design for Tasq #89. Issues #91–#102 implement it and #103 verifies the integrated system. Commands below describe the target CLI. Until cutover, see the [current workflow contract](../symphony/WORKFLOW_CONTRACT.md). See also [Symphony deviations](../symphony/DEVIATIONS.md).

## Registration and ownership

- CLI and Web UI submit requests and settings through the Issue Tracker API. `tqdev project add` accepts an SSH or HTTPS Git URL or a local path (default `.`). Use the path only to resolve `origin`. Reject file and external-command transports. Use noninteractive host Git authentication and never persist private keys or tokens, including embedded credentials, in the DB.
- The API validates transitions and stores requests, remote, base, settings, status and failure reason in the tracker DB. The existing key becomes the immutable slug, unique even while archived. Default to the repository name and allow `--slug` only at registration. The display name remains editable. Warn on duplicate remotes and accept a different slug.
- CLI selection order is `--project`, enclosing managed directory, current repository’s `origin`, then the selection saved by `project use`. Multiple origin matches require explicit selection. Stop before consulting the saved selection.
- The Orchestrator claims requests once, reports results through the API and owns Git operations, manual and automatic cleanup, and its own DB of runs and workspace metadata. The tracker never opens that DB. Project readiness is independent of issue status and queue eligibility.

## Project transitions

| Operation | Transition and effect |
| --- | --- |
| Register | Return `pending` even while the Orchestrator is offline. On startup it claims the request, enters `cloning` and creates a bare clone asynchronously. Success leads to `ready`, failure to `failed` with a visible reason. |
| Retry | Return `failed` to `pending` after correcting the cause. Only `ready` permits automatic dispatch. Reject invalid transitions. There is no `paused` state. |
| `project remove` / `restore` | Stop execution, enter `archived` and hide from normal listings. Retain slug and data. Restore through preparation checks before returning to `ready`. |
| `purge` | Refuse if any work is unsaved or unpushed. Block new runs, wait for active runs to stop and enter `deleting`. Recheck immediately before removal and abort deletion if unsaved or unpushed work is found. The Orchestrator removes the managed directory and run history. The tracker removes the project, issues, comments, settings and related records. Leave the original checkout and remote untouched. |

Request purge only after archiving. The Orchestrator checks worktrees, local branches, tags and stashes against freshly fetched refs before claiming purge and again before deletion. Unknown worktrees, external document links and failed checks prevent deletion. Check `failureReason` on the archived project, resolve the cause and request purge again. A successful `complete` report returns the last `deleting` snapshot and removes the project.

At startup and on each poll, the Orchestrator claims outstanding clone and sync requests by revision. A failed sync leaves the project ready and records the reason in `failureReason`. Request another sync to retry. If delivery fails, the running worker resends the result without repeating Git operations.

Workers sharing a tracker must share the same Tasq home. A project lock protects active operations through result delivery. If the process exits or loses the claim response, the next poll reports the interrupted operation as failed so it can be retried.

## Settings and worktrees

Use GET or PATCH on `/api/v1/settings` or `/api/v1/projects/{id}/settings`. Responses separate explicit `overrides` from `effective` values. A PATCH keeps omitted fields and clears individual overrides with JSON null. An empty hook disables that hook. Project base shares the registration field. An empty effective base selects remote HEAD. Empty model and reasoning effort defer to the runner. Timeouts use milliseconds. The default root is `projects` under the resolved Tasq home (`~/.tasq-dev/projects` for development). Supply an absolute path to override it.

Resolve each field at dispatch in increasing precedence order from built-in defaults, global DB settings and project DB overrides. Clearing an override restores inheritance. CLI and Web UI edit model, reasoning effort, prompt, concurrency, timeouts, hooks and base (`--base`, default remote HEAD). Managed execution keeps `AGENTS.md`, stops reading, generating or syncing `WORKFLOW.md` and leaves `.gitignore` unchanged at registration.

The root, branch template and retention period are global only. Under the standard root `~/.tasq/projects/`, use `<slug>/repo.git` and `<slug>/worktrees/issue-<id>`. Keep development (`tqdev`) and production roots separate.

The Orchestrator records the issue ID, project ID, absolute path and branch in `issue_worktrees`. It serializes creation and sync per slug. If the path or branch is already taken, or a saved checkout no longer matches Git, the poller records a setup failure and continues with other issues. It retries on subsequent polls without overwriting the checkout.

If Git succeeds but the database write fails, stop the worker and inspect the reported path and branch. Preserve local changes and move the conflicting worktree and branch aside with Git before retrying.

1. For new work, fetch first. Retry on failure without starting the agent. Create the branch and worktree from the selected base. Persist the generated name per issue in the Orchestrator DB before use. The default is `tasq/{project_slug}/issue-{issue_id}`. Only `{issue_id}` is required. Hold on collisions.
2. Reuse the worktree and stored name on resume even after template changes. Never automatically sync or rebase it. Manual `project sync` fetches into the bare repository without changing existing worktrees.
3. Schedule cleanup seven days by default after `done` or `cancelled`. Before manual or automatic worktree and local branch removal, recheck terminal state, retention deadline and uncommitted or unpushed work. Defer if reopened, early or unsafe. On reopen prefer the existing worktree, then an unmerged remote work branch, then the latest base.

   The Orchestrator checks managed worktrees at startup, hourly and on manual `POST /api/v1/refresh`. The global `retention_days` starts at `statusChangedAt`. Existing issues use their last update at migration. Active runs and failed fetches defer removal. After `before_remove`, check the issue and Git state again. A remote branch is merged when its tip is reachable from the fetched base.

   Removal hooks run with a minimal environment and write access limited to the checkout (macOS Seatbelt or Linux Bubblewrap). Sandbox launch failures are logged as hook failures. The Orchestrator never retries in a host shell.

## Permissions and acceptance checks

At launch the Orchestrator grants the agent and hooks write access only to the issue worktree, required Git metadata and approved caches. User hooks prepare environment variables and secrets. Run `after_create` only on creation. Failure or timeout there or in `before_run` aborts the respective operation for retry. For `after_run` and `before_remove`, warn and continue, including manual cleanup. A warning never overrides deletion safeguards.

Git objects and refs share the bare repository. Writes there can affect another issue’s history or branch even when its files are protected. Worktrees do not provide complete isolation between mutually untrusted agents.

1. Use a disposable remote and test DB on the target host. Disconnect the original checkout and run two issues concurrently through the actual sandbox without project-specific grants. Verify file edits, Git add and commit, and both allowed and denied push and PR operations under the corresponding policies.
2. From both agent and hook, attempt direct writes to the sibling worktree and both service DB files. Require permission errors and verify unchanged test data. Record the host, sandbox policy and results. Inject failures in all four hooks and check retries and warnings.
3. Exercise cleanup and purge with dirty and unpushed work separately. Check all three reopen paths, including a merged remote branch falling back to the latest base.

## Staged migration

1. Roll out compatible schema and API support first. Preserve existing IDs, relationships and legacy DB workflow settings. Keep unmigrated records readable. Exclude them from Managed dispatch and prevent legacy workers from claiming migrated or migrating projects. Stop old workers before cutover if they cannot distinguish these records.
2. Run `tqdev project migrate --dry-run` without writes. Check origin and DB setting conversion. Warn about unsupported fields and uncommitted or unpushed work. Local changes neither block migration nor transfer automatically. Preserve the old checkout and worktrees. Never read the legacy `WORKFLOW.md` during migration.
3. Run `tqdev project migrate` in place. Convert only stored DB workflow settings and enqueue asynchronous preparation. Retry failures against the same project without duplicates or fallback to legacy execution. Compare project IDs, issues, comments and history before and after, repeat the migration to check idempotence and confirm only `ready` projects run. Retire legacy support once all projects have migrated.
