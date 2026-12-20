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

`tq update` stops the Issue Tracker, orchestrator, and Web services. It installs
the release artifacts, verifies the new `tq` binary, applies Issue Tracker
migrations, and **starts only the Issue Tracker and Web**. The orchestrator
remains stopped.

Run the command only when a short interruption to the local services is
acceptable. The `-y` option skips the confirmation for this interruption and
the automatic migration.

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
