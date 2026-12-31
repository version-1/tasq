# tasq

An AI-friendly, local-first issue tracker.

Tasq helps humans and AI agents share work objectives, issue state, and outcomes through the `tq` CLI and Web UI.

[![Watch the Tasq introduction in English (1:51)](docs/site/static/img/tasq-intro-en.png)](https://version-1.github.io/tasq/video/tasq-intro-en.mp4)

Japanese counterpart: [README.ja.md](README.ja.md).

## Why Tasq?

Work needs to remain understandable when people, agents, or sessions change. Tasq focuses on keeping issues, priorities, dependencies, comments, and links to outcomes in one local system that humans and AI agents can use.

## Product Direction

Tasq is shifting its development focus to an AI-friendly, local-first issue tracker. Agent execution and orchestration will be delegated to external tools rather than expanded as Tasq's core responsibility.

The current distribution still includes the orchestrator. During the transition, its support is limited to fixes for security, data integrity, and regressions affecting existing workflows; new orchestration features and additional Symphony conformance work are paused. This announcement does not change existing commands, stored data, or runtime behavior.

Before a stable release that makes tracker-only operation the default, we will review standalone tracker validation and existing orchestrator usage, then publish whether the orchestrator will remain optional, move to a separate repository, or be retired. No removal date has been set. See the [roadmap](ROADMAP.md) for transition stages and compatibility policy.

For the problem, workflow, and complete product overview, see the [Tasq documentation site](https://version-1.github.io/tasq/).

## Features

- Issue queue for agent-sized tasks, priorities, dependencies, and comments.
- `tq` CLI for creating tasks, updating state, adding progress comments, and scripting workflows.
- Four services on `develop` — Issue Tracker, Orchestrator for issue runs, Agent for scheduled tasks, and Web. See [development setup](docs/development.md).
- Web UI for scanning projects, issues, comments, queue status, and service state.
- Managed projects registered from a Git URL or a local checkout’s `origin`.
- Release archives that include the runtime binaries needed for a binary-only local setup.

## Install

On macOS or Linux, follow [Installation](https://version-1.github.io/tasq/getting-started/install) for system requirements and custom paths. If you already use Tasq, follow [Update Tasq](https://version-1.github.io/tasq/guides/update-tasq) first.

```sh
curl -fsSLO https://raw.githubusercontent.com/version-1/tasq/main/scripts/install.sh
less install.sh
sh install.sh
export PATH="$HOME/.local/bin:$PATH"
tq version
```

After reviewing and running the installer, [start the local services and open the Web UI](https://version-1.github.io/tasq/getting-started/install#services).

## Install Tasq Tools

Install the CLI, permission check and issue planning skills together with [Tasq Tools](plugins/tasq-tools/README.md).

Use these commands for a first install after release on main. See the link above if you already registered the marketplace.

**Codex**

```sh
codex plugin marketplace add https://github.com/version-1/tasq.git --ref main && codex plugin add tasq-tools@tasq
```

**Claude Code**

```sh
claude plugin marketplace add https://github.com/version-1/tasq.git && claude plugin install tasq-tools@tasq
```

## Install TQ Factory for Codex

With Git and Codex CLI (tested with 0.179.0), run this line in a shell to fetch the public repository, register its marketplace, and install and enable the plugin.

```sh
codex plugin marketplace add https://github.com/version-1/tasq.git --ref main && codex plugin add tq-factory@tasq
```

Complete any approvals requested by your client. Start a new CLI session after installation. Restart the desktop app if you use it.

Make sure `tq` can reach a running tracker with a registered project. Ask “Use tq-factory to summarize open issues in my-project without making changes.” Replace my-project with your project key. [Updates and troubleshooting](plugins/tq-factory/README.md)

## Documentation

Visit the [Tasq documentation site](https://version-1.github.io/tasq/) for the tutorial, guides, concepts, and reference.

For a tracker-first, external-agent workflow package, see the bundled [TQ Factory plugin](plugins/tq-factory/README.md).
