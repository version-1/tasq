---
id: project-management
title: Manage Projects
---

# Manage Projects

Register a Git repository once. Orchestrator prepares a managed copy and creates a separate worktree for each issue. Your original checkout stays separate.

## Register a repository {#register}

Check the active home with `tq config` and [start the services](../getting-started/install.md#services). The user running Orchestrator must be able to fetch over SSH or HTTPS without a prompt. Use an SSH agent or credential helper and keep tokens out of URLs.

From a local checkout, check `origin` and register it. Replace `demo` throughout this guide with your project key. The key defaults to the repository name and cannot be renamed later.

```sh
git remote get-url origin
tq project add . --slug demo
tq project status demo
```

Alternatively, supply a Git URL and base branch directly, for example `tq project add git@example.org:team/demo.git --slug demo --base main`. Omit `--base` to use the remote default branch. The Web UI also accepts a Git URL in **Add Project**.

Repeat `tq project status demo` while the project is `pending` or `cloning`. Issues can run once it is `ready`. For `failed`, read the reason, fix access, and run `tq project retry demo`.

## Sync and configure

`tq project sync demo` fetches the latest refs. Resuming an issue reuses its worktree without rebasing it. Check inherited settings before changing the concurrency limit.

```sh
tq project settings --global
tq project settings --project demo
tq project settings --project demo --patch '{"max_concurrent_agents":2}'
```

Set the field to `null` to restore inheritance. See [Workflow Configuration](workflow-configuration.md) for prompts, hooks and global limits.

## Archive and restore

For a **managed project**, `tq project remove demo` archives it and `tq project restore demo` prepares it again. Check progress with `tq project status demo`.

:::warning
For legacy projects, removal deletes data. Migrate first if you want to keep it. Only use `tq project purge demo` to permanently delete an archived project's local data and history. Uncommitted or unpushed work blocks deletion. The remote is unchanged.
:::

## Migrate a legacy project {#migration}

Stop legacy workers. Save and push work you need. Migration leaves old worktrees in place and does not copy unpublished changes. On the original host, replace `legacy` with the project key and preview the migration.

```sh
tq project migrate --dry-run --project legacy
```

Only workflow settings stored in the database are imported. Review warnings about unsupported fields and correct any missing `origin` before continuing.

```sh
tq project migrate --project legacy
tq project status legacy
tq issue list --project legacy
```

Compare IDs, issues, comments, and history with the original records. If cloning fails, fix access and run `tq project retry legacy`.
