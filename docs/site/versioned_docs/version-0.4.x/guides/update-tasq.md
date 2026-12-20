---
id: update-tasq
title: Update Tasq
sidebar_position: 5
---

# Update Tasq

Use `tq update` to replace the installed Tasq CLI and local service binaries
with GitHub Release artifacts. By default, the command installs the latest
formal release.

You can also pass a published prerelease tag to `--tag`.

:::warning Service interruption and automatic migrations

The update temporarily stops the issue-tracker, orchestrator, and Web services.
It installs the release artifacts, verifies the newly installed `tq` binary,
applies database migrations, and then restarts the services.

Run the command only when a short interruption to the local services is
acceptable. The `-y` option skips the confirmation for this interruption and
the automatic migration.

:::

## Stay on 0.4.x

The updater does not remember the installer's `TASQ_VERSION`. To update from
an earlier 0.4.x release, specify the formal tag each time. Check that the
target is `v0.4.4` before confirming and that the installed version is `0.4.4` afterward.

```sh
tq version
tq update --tag v0.4.4
tq version
```

## Move to the Latest Formal Release

Without `--tag`, the update can take you to 0.5.x or later. Run the following
only if you intend to upgrade across release lines. Check the target before confirming.

```sh
tq update
tq version
```

## Skip Confirmation

To skip confirmation while staying on 0.4.x, keep `--tag` and add `-y`:

```sh
tq update --tag v0.4.4 -y
```

This option changes only the confirmation behavior. The command still stops
and restarts the services and applies database migrations.

For the complete command synopsis, see the
[CLI Reference](../reference/cli-reference.md#runtime-commands).
