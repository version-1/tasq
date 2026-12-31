---
id: update-tasq
title: Update Tasq
sidebar_position: 5
---

# Update Tasq

Use `tq update` to replace the installed Tasq CLI and local service binaries
with GitHub Release artifacts. By default, the command installs the latest
formal release.

:::warning Upgrading from v0.6.1 or earlier

The old `tq update` skips the Agent binary. Wait for active runs to finish, run `tq service stop` and back up your entire `TQ_HOME`. [Reinstall Tasq](../getting-started/install.md) with the same home, run all three migrations and check that all four services are running.

:::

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

## Skip Confirmation

Pass `-y` to run the same update without the confirmation prompt:

```sh
tq update -y
```

`-y` only skips confirmation.

## Install a Specific Version

Choose a release or prerelease that includes all four service binaries. Replace `<tag>` with its published tag, then check the installed version.

```sh
tq update --tag <tag>
tq version
```

For the complete command synopsis, see the
[CLI Reference](../reference/cli-reference.md#runtime-commands).
