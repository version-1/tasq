# v0.5.x site audit (#117)

[Japanese](site-audit-117.ja.md)

This static review covers 19 pages each under docs/site/docs and docs/site/i18n/ja/docusaurus-plugin-content-docs/current at d10c656. The baseline is v0.5.0 (3326758). Archived 0.4.x pages and development-only managed features are outside the release baseline. Append .md to each path under both roots. Each correction is an acceptance check for both languages.

| Pages | Impact and acceptance checks | Evidence |
| --- | --- | --- |
| reference/cli-reference, reference/api | Calling `project remove` an archive risks data loss. Remove restore/purge advice. List deleted records and attachments, retained directories and both 409 cases (standalone history check and embedded active run). | docs/openapi/issue-tracker.yml DELETE /api/v1/projects/{id}, internal/cli/tq/project.go |
| reference/cli-reference | URL, --slug, --base, --all and managed migration instructions fail. Show local add [--key KEY] [path], check [KEY] and list. Separate development-only operations. | docs/openapi/issue-tracker.yml /api/v1/projects, internal/cli/tq/{command,project}.go |
| reference/cli-reference | Implicit project selection fails. Require --project KEY and --title for creation and distinguish optional list filtering. | docs/openapi/issue-tracker.yml CreateIssueInput, internal/cli/tq/command_issue.go |
| reference/configuration | DB advice prevents tuning. Show the minimum of config.yaml max_concurrent_agents (default 10) and WORKFLOW.md agent.max_concurrent_agents with an example. | docs/design/configuration.md § Resolution Order |
| guides/workflow-configuration | The guide denies file loading and uses unavailable tqdev project settings. Show repository, stored override and home precedence with YAML and next-dispatch behavior. | docs/symphony/DEVIATIONS.md § Workflow Path Selection, docs/symphony/WORKFLOW_CONTRACT.md, internal/cli/tq/workflow.go |
| guides/workflow-configuration | Assuming checkout reuse breaks recovery. Document bash -lc, positive hooks.timeout_ms (default 60000), partial cleanup on after_create failure, abort on before_run and warning-only cleanup hooks. | docs/symphony/SPEC.md §5.3.4, docs/symphony/WORKFLOW_CONTRACT.md § Supported Fields |
| getting-started/install, guides/web-ui-operations | Fixed port claims can misdirect connections. Label 37651/37653 as defaults, explain fallback confirmation or -y, service status and restarting the orchestrator after tracker changes. | docs/design/operations.md, docs/design/release-binary-startup.md |
| getting-started/agent-tutorial | Service startup alone leaves ready issues waiting. Require orchestrator migration when needed, explicit start and status checks before dispatch. | docs/design/operations.md, docs/symphony/DEVIATIONS.md § Explicit Managed Execution |
| guides/update-tasq, reference/cli-reference | Expecting all services to restart stalls dispatch. Identify tracker and Web as automatic starts and explain the separate orchestrator migration check and start. | internal/cli/tq/update.go defaultUpdateRunner, docs/design/operations.md |
| getting-started/concepts/issue-tracker, getting-started/concepts/overview, getting-started/agent-tutorial | Completion language obscures waiting. Add cancellation, duplication and requeue from blocked. Distinguish customary transitions from API validation. Only done/cancelled/duplicate satisfy dependencies. Blocked/failed keep dependents pending. | docs/design/status.md, docs/openapi/issue-tracker.yml /api/v1/queue |
| getting-started/concepts/issue-tracker, guides/recover-blocked-session, reference/api | Manual recovery may race automatic replies. Explain default off, blocked → ready when enabled, in_progress on acceptance, five accepted replies, shutdown and return to blocked on failure, and the result API. | docs/design/status.md § Issue Auto OK, docs/symphony/DEVIATIONS.md § Issue Auto OK, docs/openapi/issue-tracker.yml /api/v1/issues/{id}/auto-ok-result |

In reference/configuration, clarify who starts a stopped Web UI. Match the Japanese instruction by stating that the web command fails and the operator must run service start (see internal/cli/tq/command.go).
