---
id: update-tasq
title: Update Tasq
sidebar_position: 5
---

# Update Tasq

Use `tq update` to replace the installed Tasq CLI and local service binaries
with GitHub Release artifacts. By default, the command installs the latest
formal release.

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

The updater stops all four services, installs the release and checks the installed version. The newly installed CLI runs the migrations for the tracker, orchestrator and agent, then starts the services. If a migration fails, the update stops before startup. Fix the reported error and use the same `TQ_HOME` to run `tq migrate`, `tq migrate orchestrator`, `tq migrate agent` and `tq service start` in order.

Run the command only when a short interruption to the local services is
acceptable. The `-y` option skips the confirmation for this interruption and
the automatic migration.

:::

## Upgrading from a release without agent

Older updaters, including v0.5.2, omit the agent executable. Wait for active runs to finish, run `tq service stop`, back up the same `TQ_HOME`, then follow the [installation steps](../getting-started/install.md) to reinstall the latest release and run all three migrations.

## Skip Confirmation

Pass `-y` to run the same update without the confirmation prompt:

```sh
tq update -y
```

`-y` only skips confirmation.

## Install a Specific Version

Pass `--tag` with a formal release tag to install that version:

```sh
tq update --tag v0.3.5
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
