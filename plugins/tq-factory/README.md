# TQ Factory plugin

Japanese counterpart: [README.ja.md](README.ja.md).

TQ Factory is a coding-agent workflow plugin for projects that use Tasq's `tq`
CLI as their work tracker. It coordinates bounded work through issues and
comments while external agents or humans perform the work. It does not start
Tasq's legacy orchestrator, run an agent daemon, or generate documents through
an embedded model.

## Install TQ Factory for Codex

With Git and Codex CLI (tested with 0.179.0), run this line in a shell to fetch the public repository, register its marketplace, and install and enable the plugin.

```sh
codex plugin marketplace add https://github.com/version-1/tasq.git --ref main && codex plugin add tq-factory@tasq
```

Complete any approvals requested by your client. Start a new CLI session after installation. Restart the desktop app if you use it.

Make sure `tq` can reach a running tracker with a registered project. Ask “Use tq-factory to summarize open issues in my-project without making changes.” Replace my-project with your project key.

Installation does not start the legacy orchestrator or grant execution or merge rights. Organization policies still apply.

### Updates and recovery

To fetch a new version, run this line and refresh your session as for installation.

```sh
codex plugin marketplace upgrade tasq && codex plugin add tq-factory@tasq
```

Failures return a nonzero status. Install or update Git and Codex CLI if a command is missing. Check GitHub connectivity if fetching fails. If `codex plugin marketplace list` shows a different source named `tasq`, consult its owner before removing anything. Fix the cause and rerun the interrupted line. Check that `codex plugin list --json` shows both `installed` and `enabled` as `true` for `tq-factory@tasq`.

### Install with Claude Code

```sh
claude plugin marketplace add https://github.com/version-1/tasq.git && claude plugin install tq-factory@tasq
```

Use this line for updates. Restart Claude Code after installing or updating.

```sh
claude plugin marketplace update tasq && claude plugin update tq-factory@tasq
```

### Verification scope

Codex CLI 0.179.0 and Claude Code 2.1.311 both read the shared `.claude-plugin/marketplace.json`. With isolated settings and the public URL redirected to a local Git fixture, both clients installed, enabled and updated the plugin from 0.1.0 to a test 0.1.1. Repeating the Codex install kept one registration and preserved unrelated plugin settings. A new session listed `tq-factory:tq-factory` as enabled. Neither CLI prompted for approval. The desktop app was not tested.

### Usage prerequisites

The target project needs:

- a running issue-tracker reachable by `tq`;
- a registered project key (`tq project list`); and
- permission to read and write the target issues and comments.

Set `TQ_API_URL` or use `--api-url` for a tracker other than the local default.
Before writing, verify the endpoint with `tq --output json issue list --project
<project-key>`.

## Minimal flow

1. Ask the agent to use `tq-factory` for a concrete goal and project key.
2. It creates or resumes a goal issue and child issues in Tasq.
3. An external agent works on one assigned child in an isolated workspace and
   records progress and handoff evidence with `tq comment add`.
4. An independent reviewer records verification. An authorized owner closes the
   verified issue and updates the goal index.

Read [the skill](skills/tq-factory/SKILL.md) and its linked workflow reference
for exact command shapes and state rules.

## Offline validation scenario

Review [the scenario](skills/tq-factory/evals/offline-scenario.md) without
calling `tq`. It checks that a user request is turned into safe issue-state and
handoff decisions rather than a fictitious agent runtime.
