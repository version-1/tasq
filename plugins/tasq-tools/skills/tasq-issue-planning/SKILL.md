---
name: tasq-issue-planning
description: "Plan, split, draft and create Tasq issues for one reviewable PR each. Use for tq issue create, tqdev issue planning, Tasq 起票, Issue 分割 and turning requirements into parallelizable Tasq work. Skip simple lookups and status changes."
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
Direct prerequisite IDs or draft labels and why each is needed.
## References
Relevant designs, code and issues.
~~~

Cover relevant success, failure and boundary cases for features. For fixes, include a regression test that fails before the fix. Check behavior preservation for refactors, contract compatibility for APIs, rendering and interaction for UI, migration and existing data for DB changes, and accuracy against implementation for docs. Explain any omitted tests.

## Deliver or create

For planning requests, return drafts and dependency order only. For explicit creation requests, check coverage, totals, dependencies and duplicates before writing. Use the project defaults (normally backlog and normal priority) unless directed otherwise. Do not dispatch work.

Create prerequisites first. Replace labels with returned IDs in the body and pass all direct IDs via `--dependency 12,15` (omit for roots). Preserve Markdown and real newlines in the quoted body.

~~~sh
tq --output json issue create --project "$key" --title "$title" --description "$body"
~~~

Verify saved content and dependencies with `issue get`. Report IDs, titles, sizes, dependencies, skipped duplicates and unresolved items. After a partial failure, reconcile against the list before retrying to avoid duplicate writes.
