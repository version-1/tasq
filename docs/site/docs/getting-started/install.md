---
id: install
title: Installation
sidebar_position: 2
---

# Installation

Install the Tasq CLI and its four local services, start them, and open the Web UI. The default setup needs no configuration file.

:::warning Already using Tasq?

Follow [Update Tasq](../guides/update-tasq.md) before running the installer. If you use v0.6.1 or earlier, wait for active runs to finish, stop the services, and back up your entire Tasq home before reinstalling.

:::

## Requirements

- **Platform** — macOS or Linux on Intel/AMD 64-bit (amd64) or ARM64, including Apple silicon.
- **Command line** — A POSIX shell, standard Unix utilities, `curl`, `tar`, and either `shasum` or `sha256sum`. The example uses `less` to review the script.

You can open the Web UI without signing in to GitHub or Codex. For a different data directory, [set `TQ_HOME`](#directories) before installing.

## 1. Install Tasq

Download the installer in a directory without an existing `install.sh`. Read the script and press `q` to exit `less`.

```sh
curl -fsSLO https://raw.githubusercontent.com/version-1/tasq/main/scripts/install.sh
less install.sh
```

Run the installer to get the latest stable release. Add the CLI to your current shell and check that `tq version` prints the installed version.

```sh
sh install.sh
export PATH="$HOME/.local/bin:$PATH"
tq version
```

<details>
<summary>Make tq available in new terminals</summary>

If `~/.local/bin` is missing from your usual `PATH`, add this line once to `~/.zshrc` for Zsh or `~/.bashrc` for interactive Bash. For Bash login shells, make sure your login profile loads `~/.bashrc`.

```sh
export PATH="$HOME/.local/bin:$PATH"
```

Open a new terminal and run `tq version` again.

</details>

## 2. Start the local services {#services}

The first three commands prepare the databases for Issue Tracker, Orchestrator, and Agent Service. Run them in order, then start the services and check their status.

```sh
tq migrate
tq migrate orchestrator
tq migrate agent
tq service start
tq service status
```

If a default port is busy, Tasq proposes a new set of ports for all four services. Check the addresses and enter `y` to accept. Use `tq service start -y` to accept automatically.

All four rows should show `running`. This example uses the default ports. Check the `PORT` column for the ports on your machine.

```text
SERVICE        STATE    PID    PORT   UPTIME
issue-tracker  running  12001  37651  5s
orchestrator   running  12002  37652  5s
web            running  12003  37653  5s
agent          running  12004  37654  5s
```

## 3. Open the Web UI

```sh
tq web
```

Tasq opens the local Web UI in your browser. A fresh installation has no projects or issues yet. The board below shows an example after adding a project and creating issues.

![Tasq issue board with cards grouped by status](/img/issue-board.png)

## Next steps

- **Create your first pull request** — Follow the [Agent Tutorial](agent-tutorial.md). Have Git, a GitHub account, and the GitHub CLI ready. Check your login with `gh auth status`. If you use Codex, [check its login](../guides/codex-setup.md#codex-authentication) too.
- **Schedule tasks** — [Verify Codex CLI 0.179.0 or later and sign in](../guides/codex-setup.md#codex-authentication), then [set up an Agent task](../guides/agent-tasks.md).

## Manage services

| Action | Command |
| --- | --- |
| Check status and local ports | `tq service status` |
| Stop all services after active runs finish | `tq service stop` |
| Start them again | `tq service start` |

## Installation directories {#directories}

The installer puts `tq` in `~/.local/bin`. Tasq uses `~/.tasq` as its home by default. To choose another location, add a line like this to your shell startup file and run it in the current shell **before installing**.

```sh
export TQ_HOME="$HOME/tasq-data"
```

Use the same `TQ_HOME` for installation, migrations, and service startup. Under that directory, `system/bin` holds the service binaries, `system/data` holds the databases, and `system/log` holds the logs. Use `tq service` to manage the binaries.

## Troubleshooting

- **`tq: command not found`** — Check that `~/.local/bin/tq` exists and repeat the `PATH` setup in step 1.
- **A port is busy or the browser opens the wrong page** — Check `tq service status`. Use `tq web` instead of a bookmark. If the browser does not launch, open `http://127.0.0.1:37653` with the port from the `web` row.
- **A service fails to start** — Check `TQ_HOME` and read the log for the affected service, for example `tq logs web`. If migrations are pending, wait for active runs to finish, run `tq service stop`, and [repeat step 2](#services).
