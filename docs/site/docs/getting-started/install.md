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

```sh
curl -fsSLO https://raw.githubusercontent.com/version-1/tasq/main/scripts/install.sh
less install.sh
export TQ_HOME="${HOME}/.tasq"
TQ_HOME="$TQ_HOME" sh install.sh
export PATH="${HOME}/.local/bin:${PATH}"
tq version
tq service --help
```

These Next instructions require a build whose `tq service --help` lists all four services. The installer on `main` installs the latest formal release. If its help omits Agent, use the documentation for that release or follow the [development bundle instructions](../guides/agent-tasks.md) with a separate home.

Review the installer before running it. It installs `tq` in `~/.local/bin` by
default, and installs `issue-tracker`, `orchestrator`, `agent`, and `web` in
`$TQ_HOME/system/bin`. The service binaries are managed by `tq service start`;
running them directly is not a supported distribution interface.

## Start Local Services {#services}

Tasq stores machine-local runtime data and service binaries under `TQ_HOME`. If
`TQ_HOME` was not set during installation, it uses `~/.tasq`. Use the same home
when starting services.

```sh
tq migrate
tq migrate orchestrator
tq migrate agent
tq service start
tq service status
```

`tq service start` launches all four services on local
loopback ports and writes discovery state to
`$TQ_HOME/system/state.json`.

| Service | Port |
| --- | ---: |
| issue-tracker | `37651` |
| orchestrator | `37652` |
| web | `37653` |
| agent | `37654` |

If any default port is in use, `tq service start` proposes alternative ports
for all four services. Review the addresses and enter `y` to accept them.
To accept without a prompt, run `tq service start -y`.

Check that all four rows show `running` in `tq service status`. Use the actual ports in `PORT`. Run `tq web` to open the recorded Web address. Before running scheduled tasks, [check Codex and its login](setup-guide.md#codex-authentication).

## Update Tasq

An update interrupts services and applies migrations. Wait for active runs to finish and follow [Update Tasq](../guides/update-tasq.md).

## Continue with the Tutorial

Your CLI and local services are ready. Continue to the [Agent Tutorial](agent-tutorial.md) to register a project, prepare an agent workflow, and follow an issue through to a pull request.
