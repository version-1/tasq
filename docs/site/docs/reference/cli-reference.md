---
id: cli-reference
title: CLI Reference
sidebar_position: 1
---

# CLI Reference

`tq` is the command-line interface for issue management, project setup, workflow configuration, raw API access, local services, logs, migrations, and the Web and terminal UIs.

## Global Form

```sh
tq [--api-url URL] [--output text|json] <resource> <action> [flags]
```

| Flag | Description |
| --- | --- |
| `--api-url URL` | Issue-tracker API URL. Overrides environment and state discovery. |
| `--output text\|json` | Output format. Defaults to `text`. |

API URL resolution order is `--api-url`, `TQ_API_URL`, `$TQ_HOME/system/state.json`, then `http://localhost:37651`.

## Agent tasks

See [Agent tasks across CLI and Web](../guides/agent-tasks.md) for development setup, permissions and recovery.

Set `TQ_AGENT_URL` to the Agent management base URL or override it with
`--agent-url URL` after the action and IDs. Each command resolves the
`--project` key through Issue Tracker (`--api-url`). These commands are
for operators and are excluded from AI tools.

```sh
tq agent task create --project demo --name Report --instruction - < report.txt
tq agent task list --project demo
tq agent task get 7 --project demo
tq agent task run 7 --project demo
tq agent task update 7 --project demo --repeat --cron-formula '0 9 * * *'
tq agent task cancel 7 10 --project demo
tq agent task reset-session 7 --project demo
tq agent task runs 7 --project demo
tq --output json agent task get-run 7 10 --project demo
tq agent task delete 7 --project demo
```

Creation defaults to an enabled one-shot task starting at the service's
current time. Use `--started-at 2026-12-21T09:00:00+09:00` to schedule a
specific instant. Pass text directly with `--instruction` or use `-` to
preserve stdin, including trailing newlines.

Updates preserve omitted fields. Use `--enabled=false` to disable a task
and `--enabled=true` to resume it. A completed one-shot can run manually
without changing its schedule or become recurring with `--repeat` and a
five-field numeric cron expression in service local time. `--repeat=false`
removes the expression. Check `get` for the next scheduled time and
`get-run` for the answer or error. After a conflict, refresh before retrying.
Deletion removes the session and all runs.

## Issue Commands

| Command | Purpose |
| --- | --- |
| `tq issue list [--project <key>]` | List issues, optionally scoped to one project. |
| `tq issue get <id>` | Show one issue. |
| `tq issue create [--project <key>] --title <title>` | Create an issue. |
| `tq issue auto-merge <id>` | Start Auto Merge for a review issue with a GitHub PR. Use `--status` to inspect or `--stop` to stop. Add `--orchestrator-url URL` to select the service. |
| `tq issue update <id> [flags]` | Update issue fields. |
| `tq issue watch [--interval <seconds>] [--seen-ttl <seconds>] [--verbose]` | Poll ready issues and emit JSON event envelopes. |
| `tq issue close <id>` | Move an issue to `done`. |
| `tq issue cancel <id>` | Move an issue to `cancelled`. |
| `tq issue start <id>` | Start a ready or blocked issue. |
| `tq issue submit-review <id>` | Submit work in progress for review. |
| `tq issue approve <id>` | Mark a reviewed issue as done. |
| `tq issue reopen <id>` | Return a blocked, failed, cancelled, completed or review issue to ready. |
| `tq issue report-failure <id> <operation-id> <reason>` | Report a failure once per operation ID. Reuse the ID when retrying the same report. |
| `tq issue ready <id>` | Move an issue to `ready`. |
| `tq issue draft <id>` | Move an issue to `backlog`. |
| `tq issue rename <id> <title>` | Update the title. |
| `tq issue edit <id> <description>` | Update the description. |

`issue create` requires a resolved project and `--title`. It accepts `--description`,
`--status`, `--priority`, `--assignee`, `--dependency <comma-separated-ids>`,
and `--attach`; omitted status and priority default to `backlog` and `normal`.
`issue update` requires at least one update flag. It accepts the same mutable
fields, uses `--dependency` to replace dependencies, and uses
`--clear-dependencies` to remove them; those two dependency flags cannot be
combined. Empty dependency values are rejected.

`--attach` accepts PNG, JPEG, GIF, or WebP images and appends an
`attachment://` Markdown reference. If updating that reference fails after an
upload, the CLI removes the uploaded attachment.

`tq issue watch` is intended for agent loops. It emits NDJSON event envelopes,
reads the ready queue, deduplicates emitted issues for the configured seen TTL,
and continues polling after transient API errors. `--interval` defaults to 30
seconds and must be positive; `--seen-ttl` defaults to 900 seconds and must be
greater than `--interval`. It ignores global `--output`.

## Artifact Commands

| Command | Purpose |
| --- | --- |
| `tq artifact set <issue-id> --type pull_request <url>` | Create or replace an issue pull-request URL. |
| `tq artifact delete <issue-id> --type pull_request` | Delete an issue pull-request URL. |
| `tq artifact document create <project-id> --type <type> --title <title> --file <path\|->` | Store a project-owned reference document or work report. |
| `tq artifact document list <project-id>` | List document metadata owned by a project. |
| `tq artifact document get <project-id> <document-id> [--raw]` | Read one document. |
| `tq artifact document update <project-id> <document-id> [--title <title>] [--file <path\|->]` | Update a document title and/or body. |
| `tq artifact document delete <project-id> <document-id>` | Delete an unlinked document. |
| `tq artifact document link <project-id> <document-id> <issue-id>` | Link a document to an issue. |
| `tq artifact document unlink <project-id> <document-id> <issue-id>` | Remove an issue link. |

The URL-artifact commands `artifact set` and `artifact delete` require a positive issue ID and `--type`, and support the global text and JSON output modes.

For those URL-artifact commands, only `pull_request` is currently supported. The URL must be an absolute
`http` or `https` URL with a host and no userinfo, up to 4,096 UTF-8 bytes.
Repeating `artifact set` for an issue and type replaces its URL.

Document types are `reference_document` and `work_report`. Documents are separate from the pull-request URL and owned by a project; they do not need an issue link. `link` can associate one document with several issues, including issues in other projects, and each issue sees the same body. `delete` fails while any link remains; remove links first. `--file -` reads UTF-8 Markdown from standard input; files and input are limited to 100,000 bytes. `list` omits document bodies. Normal `get` output includes metadata, while `get --raw` writes the stored Markdown body byte-for-byte, including trailing newlines.

## Comment Commands

| Command | Purpose |
| --- | --- |
| `tq comment add <issue-id> --body <body> [--details <markdown>]` | Add a comment. |
| `tq comment list <issue-id>` | List comments for an issue. |

For any comment type, use `--details` to store Markdown separately from the required `--body`. Line breaks and code fences are preserved. Read the details with `tq --output json comment list <issue-id>`.

`comment add` accepts `--type` (`general` by default; allowed values are
`progress`, `blocker`, `handoff`, and `general`), `--author` (resolved from
`TQ_AUTHOR`, the configuration's `author`, then `USER`), and `--attach` for a
PNG, JPEG, GIF, or WebP image.

## Project and Workflow Commands

| Command | Purpose |
| --- | --- |
| `tq project add [URL or path] [--slug KEY] [--base BRANCH]` | Register a managed repository. |
| `tq project use KEY` | Save the fallback project for this Tasq home. |
| `tq project status [KEY]` | Show status, operation and failure reason. |
| `tq project check [KEY]` | Show status or check legacy workflow files. |
| `tq project migrate [--dry-run] [--project KEY]` | Preview or migrate legacy checkouts in place. |
| `tq project sync [KEY]` | Request a fetch without changing worktrees. |
| `tq project retry [KEY]` | Retry failed preparation. |
| `tq project remove [-y] KEY` | Archive a managed project. Legacy removal deletes data. |
| `tq project restore KEY` | Prepare an archived project again. |
| `tq project purge [-y] KEY` | Request permanent deletion of an archived project. |
| `tq project list [--all]` | Include archived projects with `--all`. |
| `tq project settings [--project KEY] [--patch JSON]` | Read or patch overrides. Use `--global` for global settings. |
| `tq workflow add --project <key> (--file <path> \| --body <text>)` | Store a workflow override. |
| `tq workflow remove --project <key>` | Remove the stored override. |
| `tq workflow show --project <key> [--json]` | Show the resolved workflow. |

Stop legacy workers first. Run `tqdev project migrate --dry-run` on the host with the old checkouts. Omit `--project` to inspect all legacy projects. Review each origin, field mapping and warning. Unpushed commit detection uses local origin refs without fetching. Neither local changes nor worktrees are transferred.

Run `tqdev project migrate` to queue asynchronous clones. The tracker preserves IDs, issues, comments and history. Only stored workflow fields and body are imported. Existing overrides win and skipped fields are reported. No legacy WORKFLOW.md is loaded. Fix a missing or invalid origin and rerun migration. Already managed projects are skipped. For a failed clone use `tqdev project retry KEY`.

`project add` accepts an SSH or HTTPS URL or reads Git origin from a path (default `.`) without editing the checkout. The slug defaults to the repository name. Duplicate URLs produce a warning and require a distinct slug. Preparation runs asynchronously.

Issue creation and listing, status, sync, retry and settings select by `--project`, managed directory, origin, then `project use`. Multiple origin matches require explicit selection. With no selection, issue listing returns all issues.

`tqdev project settings --patch '{"model":"example","base":null}'` sets the model and restores base inheritance. Confirm remove and purge by typing the slug or skip confirmation with `-y`.

`workflow show` reads the legacy DB record only. Check managed execution settings with `tq project settings --project KEY`.

## Runtime Commands

| Command | Purpose |
| --- | --- |
| `tq service start` | Start issue-tracker, orchestrator, agent and Web UI. |
| `tq service stop` | Stop local services. |
| `tq service status` | Show service status. |
| `tq orchestrator start` | Start only the local orchestrator; requires a running local issue-tracker. |
| `tq orchestrator stop` | Gracefully stop only the local orchestrator. |
| `tq orchestrator status` | Show local orchestrator status. |
| `tq logs <service> [-n <lines>] [-f]` | Read service logs. |
| `tq migrate` | Apply issue-tracker migrations. |
| `tq migrate orchestrator` | Apply orchestrator migrations. |
| `tq migrate agent [down\|status]` | Apply, roll back one migration or inspect the Agent database only. |
| `tq migrate down` | Roll back migrations. |
| `tq migrate status` | Show migration status. |
| `tq web` | Open the running Web UI. |
| `tq tui` | Open the experimental read-only terminal UI. Aliases: `tq console`, `tq c`. |
| `tq config` | Show build, home-directory, and resolved configuration information. |
| `tq version` | Print version information. |
| `tq update [-y] [--tag <tag>]` | Install a release, migrate all three databases, and start all four services. |

Log services are `tracker` or `issue-tracker`, `orchestrator`, `agent`, and `web`.

Run `tq migrate`, `tq migrate orchestrator` and `tq migrate agent` before startup. `service start` checks all three databases for pending migrations. Default ports are 37651 (issue-tracker), 37652 (orchestrator), 37653 (Web) and 37654 (agent). A conflict triggers a proposal for four alternative loopback ports. Pass `-y` to accept automatically. `service stop` stops Web, agent, orchestrator and issue-tracker in order. `service status` reports state, PID, port and uptime and supports JSON.

`logs` reads files under `$TQ_HOME/system/log/`, supports `-n` and `-f`, and
does not support JSON output. `web` opens the URL from service state and fails
if the Web UI is not running.

`tq tui [--orchestrator-url URL]` requires a terminal and supports only text output. It reads issues, comments, artifacts, and available run state without sending mutation requests. It discovers an orchestrator only when its local state belongs to the configured issue-tracker; use `--orchestrator-url` for an intentional remote pairing.

`tq config` prints the version, build profile, `TQ_HOME` override, resolved home directory, configuration file path, and resolved values. It does not print the raw YAML. Use global `--output json` for scripts.

`tq update` displays the current and target versions and asks for confirmation before stopping services. It installs the latest formal release by default and verifies the installed version with `tq version`. `-y` skips confirmation. `--tag` selects a release or prerelease tag.

The development build `tqdev` defaults to `~/.tasq-dev`. Keep its `TQ_HOME` separate from the release home `~/.tasq`.

`tq update` is unavailable when the binary has a non-empty build profile such as `dev`, because generic release artifacts do not retain that profile.

For step-by-step examples and service interruption guidance, see
[Update Tasq](../guides/update-tasq.md).

## Raw API Command

Use `tq api` for an issue-tracker operation that has no typed command:

```sh
tq api GET /api/v1/issues --query states=ready
tq api POST /api/v1/issues --header 'X-Request-ID: local-123' --data @request.json
```

```text
tq api <method> <path> [--query key=value] [--header 'Name: value'] [--data value|@file|-]
```

The path must be an allowlisted, unencoded absolute `/api/v1/...` path. Complete URLs, fragments, dot segments, empty segments, and trailing slashes are rejected. `--query` and `--header` are repeatable. `--data` accepts a literal value, `@file`, or `-` for standard input and is available only for `POST`, `PUT`, and `PATCH`.

The command does not prompt before writes or deletes, does not follow redirects, and times out after 10 seconds. Response bytes are written unchanged, so global `--output` does not transform them. Exit status is `0` for HTTP `2xx`, `1` for HTTP or transport failures, and `2` for invalid usage, input, or a request outside the allowlist.
