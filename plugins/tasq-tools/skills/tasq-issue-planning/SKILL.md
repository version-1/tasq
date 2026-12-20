---
name: tasq-issue-planning
description: "Plan, split, draft and create Tasq issues with fixed branch names and dependency-stacked PRs. Use for tq issue create, tqdev issue planning, Tasq 起票, Issue 分割 and turning requirements into parallelizable Tasq work. Skip simple lookups and status changes."
---

# Plan Tasq issues

## Establish scope

1. Identify the requested outcome, project key and CLI profile. Keep the same target throughout. Use [[tasq-cli]] for invocation details.
2. Read project instructions, relevant contracts, comparable implementations and tests. Identify existing behavior, likely files and validation commands. Label assumptions when evidence is limited.
3. Check `tq --output json issue list --project KEY` and inspect plausible matches with `tq issue get ID`. Compare outcomes and acceptance criteria, including completed work. Reference existing coverage and draft only the gap. Leave existing issues unchanged unless authorized. If checks are unavailable, mark them pending and provide drafts. Resolve material ambiguity before writing.

## Split by outcome

Each issue delivers one PR that can be reviewed, verified and merged after its prerequisites while preserving existing behavior outside the requested change. Keep implementation and its tests together. Combine UI and backend when they form one small outcome.

- Estimate additions plus deletions from comparable files, including tests, docs and migrations. Exclude generated code, lock files and pure moves or renames. Count edits made during a move. Show the breakdown and significant exclusions separately.
- Aim for 500–1,000 counted lines. Keep smaller independent changes small. Above 1,000, first try splitting by behavior or a backward-compatible contract. Document why an indivisible exception must land together and how to verify it.
- Map direct prerequisites only. If a shared contract unlocks parallel work, settle it first. Check shared files for conflicts and adjust ownership. Reject cycles. For example, API and UI can follow a contract independently, then a cross-system check can depend on both. Each branch still includes its own tests.

## Plan the branch stack before filing

Let downstream work start while the upstream PR is in review. Before creating the first issue, assign every new issue a unique, concrete head branch. Follow repository naming rules, otherwise use `codex/<project>-<outcome-slug>`. Check the plan, existing issues and known local/remote branches for collisions. Keep names stable across ID assignment, title changes and retries. Never guess a future issue ID. Record the plan only. Do not create branches or PRs during planning.

Use the repository's normal PR target as the integration branch (Tasq uses `develop`). The planned base is both the branch starting point and the PR target.

- Roots and independent work start from the integration branch. Stack only on an unmerged code prerequisite whose changes the child needs. For merged work, use the branch containing it. A completion-only prerequisite supplies no base. Start only when all actual start conditions hold. Siblings share a base and stay parallel. For example, with A → B → C and A → D, B and D target A, while C targets B.
- A PR has one base. Choose the parent that enables the first useful change. Record other inputs and when each is needed. Start the independent portion immediately on that base. Verify all inputs together before merging, using an isolated integration check if needed. Keep sibling commits out of the child diff.
- Reuse confirmed branch names for existing prerequisites. If a required parent is unknown, flag it in drafts and resolve it before filing. Keep the child in backlog until the published parent head contains what it needs. At that point it can be made ready and branched from that head even during parent review. Record this trigger explicitly. Only change status when authorized.
- Separate stack links from queue blockers. A parent in `review` still blocks `--dependency`. Record stack-only links in the body, never in that flag. Reserve the flag for prerequisites that truly require a terminal state before any work can start. Check actual results before relying on a closed issue.
- Merge ancestors first. Do not merge the child into an open parent's branch. When a parent lands, follow its new base up to the nearest outstanding ancestor or integration branch. Retarget the child PR and refresh its diff per repository rules, keeping the child's head fixed. Record this handoff in the issue.

## Draft a standalone issue

Use the user's language. Give each issue a specific outcome-oriented title. Include the following sections even when a short “none” suffices. State design constraints and leave implementation choices open.

~~~markdown
## Background and goal
Current problem and intended outcome.
## Changes
Observable behavior and required contracts.
## Scope
Affected features, modules and likely paths.
## Out of scope
Explicit boundaries and deferred work.
## Acceptance criteria
- [ ] Given a concrete condition, a verifiable result occurs.
## Verification
Cases, expected results and known commands.
## Estimated diff
Counted lines by area, evidence, exclusions and any exception.
## Dependencies
List direct prerequisites by ID or draft label, reason, start condition and whether each blocks the queue.
## Branch and PR stack
Head branch, initial base, stack parent (or none), merge gates and target after the parent merges.
## References
Relevant designs, code and issues.
~~~

Cover relevant success, failure and boundary cases for features. For fixes, include a regression test that fails before the fix. Check behavior preservation for refactors, contract compatibility for APIs, rendering and interaction for UI, migration and existing data for DB changes, and accuracy against implementation for docs. Explain any omitted tests.

## Deliver or create

For planning requests, return drafts and a dependency-ordered table of issues, heads and bases. For explicit creation requests, check coverage, totals, dependencies and duplicates before writing. Use the project defaults (normally backlog and normal priority) unless directed otherwise. Do not dispatch work.

Create prerequisites first. Replace labels with returned IDs in the body and pass only queue-blocking IDs via `--dependency 12,15`. Omit the flag for roots and stack-only children. Preserve Markdown and real newlines in the quoted body.

~~~sh
tq --output json issue create --project "$key" --title "$title" --description "$body"
~~~

Verify saved content, head/base pairs and the exact queue-blocking IDs with `issue get`. Report IDs, titles, sizes, heads, bases, dependencies, skipped duplicates and unresolved items. After a partial failure, reconcile against the list before retrying to avoid duplicate writes.
