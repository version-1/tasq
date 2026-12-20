---
id: install
title: Installation
sidebar_position: 2
---

# Installation

Install Tasq and start its local services before following the [Agent Tutorial](agent-tutorial.md).

## Install the CLI

Choose `TQ_HOME` before installing. The installer puts the public `tq` command
on your `PATH` and installs the private service binaries under the selected
home.

For a fresh installation that matches this guide, select the `v0.4.4` release.
Without `TASQ_VERSION`, the installer defaults to the latest formal release,
which may be 0.5.x or later.

```sh
curl -fsSLO https://raw.githubusercontent.com/version-1/tasq/v0.4.4/scripts/install.sh
less install.sh
export TQ_HOME="${HOME}/.tasq"
TASQ_VERSION=v0.4.4 sh install.sh
export PATH="${HOME}/.local/bin:${PATH}"
tq version
```

Before starting services, check that `tq version` reports `0.4.4`.

Review the installer before running it. It installs `tq` in `~/.local/bin` by
default, and installs `issue-tracker`, `orchestrator`, and `web` in
`$TQ_HOME/system/bin`. The service binaries are managed by `tq service start`;
running them directly is not a supported distribution interface.

## Start Local Services

Tasq stores machine-local runtime data and service binaries under `TQ_HOME`. If
`TQ_HOME` was not set during installation, it uses `~/.tasq`. Use the same home
when starting services.

```sh
tq migrate
tq service start
tq service status
```

`tq service start` launches the issue-tracker, orchestrator, and Web server on
fixed local loopback ports and writes discovery state to
`$TQ_HOME/system/state.json`.

| Service | Port |
| --- | ---: |
| issue-tracker | `37651` |
| orchestrator | `37652` |
| web | `37653` |

## Update Tasq

To update an earlier 0.4.x installation to `v0.4.4`, specify `--tag` on each update.
Skip this step if you already have `0.4.4`. Use plain `tq update` only to move
to the latest formal release, which may be in a different series.

```sh
tq version
tq update --tag v0.4.4
tq version
```

:::warning Service interruption and automatic migrations

`tq update` temporarily stops the local services, installs the release,
applies database migrations, and restarts the services. Do not start an update
while uninterrupted local service access is required.

:::

See [Update Tasq](../guides/update-tasq.md) for confirmation-free updates
and installing a specific formal or prerelease version.

## Continue with the Tutorial

Your CLI and local services are ready. Continue to the [Agent Tutorial](agent-tutorial.md) to register a project, prepare an agent workflow, and follow an issue through to a pull request.
