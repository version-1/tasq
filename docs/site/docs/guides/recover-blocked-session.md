---
id: recover-blocked-session
title: Recover a Blocked Session
sidebar_position: 4
---

# Recover a Blocked Session

When Codex becomes blocked, loses terminal connectivity, or needs to continue
from another shell, resume the saved session instead of starting from scratch.

## Check Auto OK before resuming manually

Check [Auto OK](../getting-started/concepts/issue-tracker.md) in the issue card's actions menu in the Web UI. It is off by default.

- **For automatic recovery**, enable Auto OK on the `blocked` issue. It moves to `ready` immediately. When its turn comes, Tasq sends `ok` to the latest thread. On acceptance, the issue normally moves to `in_progress` and `tasq-auto-ok` posts a progress comment. Avoid resuming manually while the reply is queued or the turn is running.
- **For manual recovery**, turn Auto OK off before dispatch to cancel the pending reply and confirm the issue returns to `blocked`. Even when Auto OK switches off after the fifth acceptance, that turn still runs. Check **Activity** to make sure the run has ended before continuing below.

For managed projects, Tasq retries workspace preparation on a later poll and keeps the pending Auto OK reply.

If thread recovery, startup, or reply acceptance fails, the count stays unchanged, Auto OK switches off, and the issue returns to `blocked`. Check the blocker comment and address the cause before resuming. A failure after acceptance is an ordinary run failure and can trigger another reply if the issue becomes `blocked` again.

## Find the Thread ID

1. Open the issue in the Web UI.
2. Open the **Activity** tab.
3. Find the latest run row.
4. Copy the thread ID from that run.

The thread ID identifies the Codex session that was working on the issue. Use
it when you resume from the CLI.

## Resume from the CLI

Run `codex resume` from the repository checkout and pass the thread ID copied
from the Activity tab:

```sh
codex resume <thread id>
```

If the Web UI does not have a thread ID for the run, fall back to the Codex CLI
session picker:

```sh
codex resume
```

You can also resume the latest session from the current working directory:

```sh
codex resume --last
```

## Re-anchor the Session

After resuming, send a short recovery prompt that states what changed while the
session was blocked:

```text
Continue the previous task. First run git status, inspect the latest diff, and
then proceed from the current repository state.
```

Resumed sessions keep the prior transcript and plan history, so Codex can use
the earlier context while still re-checking the current working tree before
editing.
