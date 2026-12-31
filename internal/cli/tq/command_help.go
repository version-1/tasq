package tq

import (
	"fmt"
	"io"
)

func printRootHelp(w io.Writer) {
	fmt.Fprintln(w, "Usage: tq [--api-url URL] [--output text|json] <resource|command> <action> [flags]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Resources:")
	fmt.Fprintln(w, "  agent    manage scheduled tasks, sessions, and run history")
	fmt.Fprintln(w, "  issue    create, get, list, update, and shortcut issue actions")
	fmt.Fprintln(w, "  comment  add and list issue comments")
	fmt.Fprintln(w, "  artifact set and delete issue artifacts")
	fmt.Fprintln(w, "  project  manage repositories, operations and settings")
	fmt.Fprintln(w, "  workflow manage stored legacy workflows")
	fmt.Fprintln(w, "  api      send an allowlisted raw issue-tracker API request")
	fmt.Fprintln(w, "  migrate  apply, roll back, and inspect local database migrations")
	fmt.Fprintln(w, "  web      open the running Web UI in the default browser")
	fmt.Fprintln(w, "  service  start, stop, and inspect local services")
	fmt.Fprintln(w, "  orchestrator  start, stop, and inspect the local orchestrator")
	fmt.Fprintln(w, "  logs     show and follow service logs")
	fmt.Fprintln(w, "  config   show resolved local configuration")
	fmt.Fprintln(w, "  version  show version information")
	fmt.Fprintln(w, "  update   update tq from a GitHub Release and restart services")
	fmt.Fprintln(w, "  tui      open the experimental read-only terminal UI (aliases: console, c)")
}

func printTUIHelp(w io.Writer) {
	fmt.Fprintln(w, "Usage: tq [--api-url URL] [--output text] tui [--orchestrator-url URL]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Aliases: tq console, tq c")
	fmt.Fprintln(w, "Read-only experimental terminal UI for issues, comments, artifacts, and run state.")
}

func printArtifactHelp(w io.Writer) {
	fmt.Fprintln(w, "Usage: tq artifact <action> [flags]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Actions:")
	fmt.Fprintln(w, "  set     Set an artifact (tq artifact set <issue_id> --type pull_request <url>)")
	fmt.Fprintln(w, "  delete  Delete an artifact (tq artifact delete <issue_id> --type pull_request)")
	fmt.Fprintln(w, "  document  Create, list, get, update, delete, link, or unlink Markdown document artifacts")
}

func printAPIHelp(w io.Writer) {
	fmt.Fprintln(w, "Usage: tq api <method> <path> [--query key=value] [--header 'Name: value'] [--data value|@file|-]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Send a raw request to an allowlisted /api/v1 path. Response bytes are written unchanged to stdout.")
}

func printConfigHelp(w io.Writer) {
	fmt.Fprintln(w, "Usage: tq config")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Show the build profile, TQ_HOME override, resolved home, and local configuration.")
}

func printIssueHelp(w io.Writer) {
	fmt.Fprintln(w, "Usage: tq issue <action> [flags]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Actions:")
	fmt.Fprintln(w, "  create   Create an issue (--project KEY optional)")
	fmt.Fprintln(w, "  get      Get an issue by ID")
	fmt.Fprintln(w, "  list     List issues (--project KEY optional)")
	fmt.Fprintln(w, "  watch    Poll ready issues and emit JSON events (--interval, --seen-ttl, --verbose)")
	fmt.Fprintln(w, "  auto-merge <id> [--stop|--status] [--orchestrator-url URL]   Start, stop or inspect Auto Merge")
	fmt.Fprintln(w, "  update   Update an issue")
	fmt.Fprintln(w, "  start | submit-review | approve | reopen <id>  Apply a workflow transition")
	fmt.Fprintln(w, "  report-failure <id> <operation-id> <reason>  Report a failure once")
	fmt.Fprintln(w, "  close    Mark an issue as done")
	fmt.Fprintln(w, "  cancel   Mark an issue as cancelled")
	fmt.Fprintln(w, "  ready    Mark an issue as ready")
	fmt.Fprintln(w, "  draft    Move an issue to backlog")
	fmt.Fprintln(w, "  rename   Rename an issue")
	fmt.Fprintln(w, "  edit     Update an issue description")
}

func printCommentHelp(w io.Writer) {
	fmt.Fprintln(w, "Usage: tq comment <action> [flags]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Actions:")
	fmt.Fprintln(w, "  add      Add a comment to an issue")
	fmt.Fprintln(w, "           tq comment add <issue-id> --body TEXT [--details MARKDOWN] [--type TYPE] [--author NAME] [--attach PATH]")
	fmt.Fprintln(w, "  list     List comments for an issue")
}

func printProjectHelp(w io.Writer) {
	fmt.Fprintln(w, "Usage: tq project <action> [flags]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Actions:")
	fmt.Fprintln(w, "  add [URL|path] [--slug KEY] [--base BRANCH]  Register origin (default .), slug defaults to repository name")
	fmt.Fprintln(w, "  use KEY                     Save fallback project")
	fmt.Fprintln(w, "  status|check [KEY]          Show state, operation and failure")
	fmt.Fprintln(w, "  sync|retry [KEY]            Request fetch or retry failed preparation")
	fmt.Fprintln(w, "  migrate [--dry-run] [--project KEY]  Convert legacy projects and queue preparation")
	fmt.Fprintln(w, "  remove [-y] KEY             Archive managed project or delete legacy project")
	fmt.Fprintln(w, "  restore KEY                 Prepare archived project again")
	fmt.Fprintln(w, "  purge [-y] KEY              Request permanent deletion of archived project")
	fmt.Fprintln(w, "  list [--all]                Include archived projects with --all")
	fmt.Fprintln(w, `  settings [--global|--project KEY] [--patch '{"model":"example","base":null}']  Show or edit settings; null restores inheritance`)
	fmt.Fprintln(w, "Selection for status, sync, retry, settings and issue create/list: --project KEY, managed directory, unique origin, then use.")
}

func printProjectRemoveHelp(w io.Writer) {
	fmt.Fprintln(w, "Usage: tq project remove [-y] <project-key>")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Flags:")
	fmt.Fprintln(w, "  -y  Archive managed project or delete legacy project without confirmation")
}

func printWorkflowHelp(w io.Writer) {
	fmt.Fprintln(w, "Usage: tq workflow <action> [flags]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Actions:")
	fmt.Fprintln(w, "  add      Add or replace a project workflow override (--project KEY and --file PATH or --body TEXT required)")
	fmt.Fprintln(w, "  remove   Remove a project workflow override (--project KEY required)")
	fmt.Fprintln(w, "  show     Show the stored legacy project workflow")
}
