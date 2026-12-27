---
id: update-tasq
title: Update Tasq
sidebar_position: 5
---

# Update Tasq

Use `tq update` to replace the installed Tasq CLI and local service binaries
with GitHub Release artifacts. By default, the command installs the latest
formal release.

## Upgrade from v0.6.x to v0.7.0 {#auto-merge}

Wait for active runs to finish, stop services with `tq service stop`, and back up your Tasq home. The v0.6.x updater migrates only the issue tracker. Apply the Orchestrator migration before restarting it.

```sh
tq update --tag v0.7.0
tq migrate orchestrator
tq orchestrator start
tq service status
```

On an In Review card with a GitHub PR and a resumable session, open **…** and enable **Auto Merge**. This lets the agent fix CI failures, push changes and merge after required checks and approvals. Stopping cannot undo a merge request already sent to GitHub.

## Upgrade from v0.5.3 to Managed Projects {#managed-projects}

Wait for active runs to finish, stop services with `tq service stop`, and back up the entire Tasq home. Check that each checkout has an accessible Git origin. Uncommitted files and unpushed commits stay in the original checkout. Save any work needed in the managed clone to the remote first.

`tq update` migrates the tracker and starts the tracker and Web. Migrate the Orchestrator separately and preview the project changes.

```sh
tq update --tag v0.6.0
tq migrate orchestrator
tq project migrate --dry-run
```

Review warnings and skipped settings before continuing. Replace `my-app` with your project key. Repeat the migration for each project, then start the Orchestrator once.

```sh
tq project migrate --project my-app
tq orchestrator start
tq project status my-app
```

Wait for `ready` before queuing work. Check prompts and hooks with `tq project settings --project my-app`. If preparation fails, correct Git access and run `tq project retry my-app`.

## Migrate from v0.4.x or earlier to v0.5.x {#migration}

Use these steps once for a local installation. They install v0.5.0 before running migrations so the new CLI applies the full set of changes. An older `tq update` can run the old CLI's migrations.

All of these releases can migrate directly with their standard SQLite schemas. No intermediate release is required.

- **v0.1.0 and v0.2.0** predate migration tracking. The initial migration creates missing tables and leaves existing ones in place. Expect the initial migration to appear as `pending`. The old v0.1.0 `workspaces` table is no longer used.
- **v0.3.0–v0.3.6 and v0.4.0–v0.4.4** already use migration history. The new CLI skips applied versions. The installer also works for v0.3.0, which lacks `tq update`.

If you changed the schema or lost migration history, test on a copy first. Reapplying a column addition can fail.

### 1. Record the current state and stop services

Run these commands in your usual shell. Keep the same `TQ_HOME` throughout (default `~/.tasq`). Record the version, project keys and a few issue IDs, titles and statuses. Let active runs finish before stopping services.

```sh
export TQ_HOME="${TQ_HOME:-$HOME/.tasq}"
tq version
tq project list
tq issue list
tq service stop
tq service status
```

### 2. Back up the installation

Confirm all services have stopped and `$TQ_HOME/system/data/issues.sqlite` exists. Copy the entire home, including databases, attachments, configuration and workflows, to a new private directory outside it. Save the old CLI separately and back up any external configuration. Verify the copies before continuing.

```sh
backup=$(mktemp -d "$HOME/tasq-backup.XXXXXX") &&
cp -a "$TQ_HOME/." "$backup/home" &&
cp "$(command -v tq)" "$backup/tq" &&
ls -l "$backup/home/system/data" "$backup/tq"
```

### 3. Install v0.5.0 and migrate the tracker

Download and review the installer in an empty directory. If your CLI lives outside `~/.local/bin`, set `TASQ_INSTALL_DIR` to its directory first.

```sh
curl -fsSLO https://raw.githubusercontent.com/version-1/tasq/v0.5.0/scripts/install.sh
less install.sh
TASQ_VERSION=v0.5.0 sh install.sh
tq version
tq migrate status
```

Check that the version is v0.5.0 and the displayed path points to your existing database. Stop if either differs. Apply pending changes and confirm that every entry reads `applied`.

```sh
tq migrate
tq migrate status
```

### 4. Restart and verify your data

```sh
tq service start
tq service status
tq project list
tq issue list --project my-project
```

Replace `my-project` with a saved key. Check that issue-tracker and Web are running, compare the results with step 1 and open an existing attachment in Web. Check your workflow settings before resuming agent runs.

### 5. Resume agent runs if needed

In v0.5.0, `tq migrate status` and `tq migrate` cover only the tracker. With the tracker running, migrate the orchestrator separately. Start it only after migration succeeds.

```sh
tq migrate orchestrator
tq orchestrator start
tq orchestrator status
```

### Recover from a failed migration

1. Stop writes. Run `tq service stop` and verify shutdown. Keep the error, logs under `$TQ_HOME/system/log` and the failed home for diagnosis. If lists are empty, check `TQ_HOME` and the database path first.
2. To revert, move the failed home aside and copy `$backup/home` back to the original path. Restore `$backup/tq` to the original CLI path and restore external settings. Changes since the backup will be missing. Avoid mixing old binaries with upgraded databases. `tq migrate down` rolls back only one tracker migration and can discard data.
3. Confirm the old version with `tq version`, restart with `tq service start` and repeat the project and issue checks.

## Update to the Latest Formal Release

Check the current version, run the update, and confirm the installed version:

```sh
tq version
tq update
tq version
```

Before making changes, `tq update` displays the current and target versions and
asks for confirmation.

:::warning Service interruption and automatic migrations

`tq update` stops the Issue Tracker, orchestrator, and Web services. It installs
the release artifacts, verifies the new `tq` binary, applies Issue Tracker
migrations, and **starts only the Issue Tracker and Web**. The orchestrator
remains stopped.

Run the command only when a short interruption to the local services is
acceptable. The `-y` option skips the confirmation for this interruption and
the automatic migration.

Starting from v0.5.3 or later, the updater runs the newly installed CLI with the same `TQ_HOME`. It runs `tq migrate`, then `tq service start`. Starting from v0.7.0, it also runs `tq migrate orchestrator` between those commands. If migration fails, services stay stopped. Resolve the error and repeat the commands in order.

An update started from v0.5.2 or earlier still uses the old updater. If startup reports pending migrations after installation, check `~/.local/bin/tq version`, then run `~/.local/bin/tq migrate` and `~/.local/bin/tq service start`.

If v0.5.2 installs the new CLI but cannot confirm alternative ports in a non-interactive shell, verify the installed version and run `~/.local/bin/tq service start -y` to accept alternative ports. Starting with v0.5.3, `tq update -y` passes that choice to service startup.

:::

## Resume Agent Execution After Updating

Apply any pending orchestrator migrations, then start the orchestrator separately.

```sh
tq migrate orchestrator
tq orchestrator start
```

## Skip Confirmation

Pass `-y` to run the same update without the confirmation prompt:

```sh
tq update -y
```

`-y` only skips confirmation. To resume agent execution, start the orchestrator
as described above.

## Install a Specific Version

Pass `--tag` with a formal release tag to install that version:

```sh
tq update --tag v0.5.0
```

Prerelease tags are also supported:

```sh
tq update --tag v0.4.0-rc.1
```

After either command completes, verify the installed version:

```sh
tq version
```

For the complete command synopsis, see the
[CLI Reference](../reference/cli-reference.md#runtime-commands).
