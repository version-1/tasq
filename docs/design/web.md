# Web UI Design

The Web UI is a Vite + React + TypeScript single-page app served by `cmd/web`. The Go server embeds the production build, serves SPA fallback routes, and proxies API calls.

## Agent UI

The Agent service embeds `cmd/web/frontend/apps/agent/dist` and serves it
on the same loopback listener as its management API. Open the actual Agent
address recorded at startup. The port may differ from the default.
The UI works without the Issue Tracker Web process.

The home page (`/`) and task detail page (`/projects/:projectId/tasks/:taskId`)
accept direct navigation and reloads. Both IDs are positive decimal numbers.
Use origin-relative `/api/v1/` URLs for management requests. Missing assets
and unknown API paths return 404.

Run `npm ci` and `npm run build:apps` in `cmd/web/frontend` before testing
all Go packages. For Agent alone, use `npm test -w @tasq/agent` and
`npm run build -w @tasq/agent` after installation.

## Switching services

Click **Agent** or **Issue Tracker** at the bottom of the sidebar. It connects project
Issues and Tasks in the same browser tab
(`/?project=<id>`). With no project selected it connects Dashboard and
All Tasks. If the selected project cannot be resolved, switching is disabled.

Service startup passes the actual browser origins to Web (`-agent-url`) and
Agent (`-web-url`), including fallback ports. When starting them separately,
set both flags and open the configured origins. Without a peer origin the
current app still works and switching is unavailable.

When you click the button, the browser reads the local
`GET /ui/peer` and checks the service name from the peer's `GET /ui/health`.
Only the health check allows cross-origin reads from the configured peer.
When the peer uses `127.0.0.1`, the health check also accepts `localhost` with
the same scheme and port. Switching from `localhost` keeps that hostname.
The check omits credentials and times out after 2.5 seconds. If the check fails, you stay on the current page. Click the same button to retry.

## Routes

User-facing views are split by React Router routes:

- `/dashboard`
- `/dashboard/table`
- `/dashboard/dependencies`
- `/dashboard/stats`
- `/projects/:projectKey`
- `/projects/:projectKey/issues`
- `/projects/:projectKey/table`
- `/projects/:projectKey/dependencies`
- `/projects/:projectKey/settings`
- `/issues/:id`
- `/settings`

The root `/` route redirects to `/dashboard`.
The project detail root `/projects/:projectKey` redirects to `/projects/:projectKey/issues`.
Dashboard pages have exactly three fixed tabs:

- `board`: shows the issue board across all projects.
- `table`: shows a paginated issue table across all projects.
- `dependencies` shows one graph or a graph per connected group.

Dashboard metrics remain available directly at `/dashboard/stats`.

Project detail tabs include the following views.

- `issues`: shows the existing issue board scoped to the selected project.
- `table`: shows a paginated issue table scoped to the selected project.
- `dependencies` shows dependencies between issues in the selected project as one graph or by connected group.
- `settings`: shows the synchronized `WORKFLOW.md` for the selected project as read-only data.

The project settings tab reads from the existing issue-tracker endpoint `GET /api/v1/projects/{id}/workflow`. It renders `ProjectWorkflow.body` as sanitized Markdown, renders `ProjectWorkflow.frontmatter` as a recursive key-value tree, and displays `ProjectWorkflow.updatedAt` as the synchronization timestamp. It must not read local `WORKFLOW.md` files directly and must not expose editing controls.

## Rendering Model

The Web UI runs entirely in the browser. Keep browser state, API calls, routing, and translation concerns in React code under `cmd/web/frontend/apps/issue-tracker/src`.

The Go server owns:

- serving `cmd/web/frontend/apps/issue-tracker/dist` through `go:embed`
- returning `index.html` for non-API SPA routes
- proxying `/tracker/*` to the issue-tracker
- proxying `/orchestrator/*` to the orchestrator

Do not add server-rendered UI behavior to `cmd/web`. If runtime configuration is needed, prefer explicit Go flags or proxy paths over build-time browser environment variables.

## Desktop notifications

Enable desktop notifications in `/settings` and grant browser permission. The
preference defaults to off and is saved in local storage for this origin.
Use HTTPS or localhost with a browser that supports Notifications and Web Locks.

The first successful summary establishes a baseline. Subsequent polls compare
issue statuses across all projects. Tabs on the same origin share the latest
status snapshot and suppress alerts while any Tasq tab has focus. A transition
to `review` or `blocked` opens the issue when clicked. Multiple transitions in
one poll produce one notification with counts that opens `/dashboard`.
Background polling can be delayed. Closing all tabs stops notifications.

## API Client

The issue-tracker API client is generated from `docs/openapi/issue-tracker.yml` with Orval.
The orchestrator API client is generated from `docs/openapi/orchestrator.yml` with Orval.

Run the generator from `cmd/web/frontend` whenever either OpenAPI definition changes:

```sh
npm run generate:api
```

Generated files live under `cmd/web/frontend/apps/issue-tracker/src/lib/generated` and must not be edited manually. Route-facing code should import API types through `cmd/web/frontend/apps/issue-tracker/src/lib/types.ts` unless it needs a generated operation directly.

## Frontend Ownership

The frontend component placement and directory-shape rules are maintained in
[Frontend Design](../../cmd/web/frontend/docs/design.md). Use that document
when adding or moving frontend UI.

## Internationalization

The Web UI uses `react-i18next` for display strings.

Supported languages:

- Japanese (`ja`)
- English (`en`)

Keep user-facing UI text in `cmd/web/frontend/apps/issue-tracker/src/lib/i18n.ts`. Components should render translated text with `useTranslation()` instead of hard-coded display strings. User-provided issue content, API identifiers, and route path segments can remain untranslated.

## Artifact links

Issue cards show an `Open pull request` context-menu item only when the issue has a `pull_request` artifact. The issue details sidebar similarly shows an `Artifacts` section with a `Pull request` link only when that artifact exists. Neither surface renders an empty section, placeholder, or editing control when artifacts are absent.

Both links open the external URL in a new tab without an opener. Artifact creation, updating, and deletion remain CLI and API operations; the Web UI is display-only for artifacts.

## Theme and Tokens

Theme resolution, color tokens, and styling conventions are maintained in the
[UI Design System](../../cmd/web/frontend/docs/ui-design-system.md).

## Styling

The frontend uses CSS Modules for component and page styling.

Keep `cmd/web/frontend/packages/ui/src/globals.css` limited to global tokens and base element resets. Feature-specific styles must live next to the component that owns the markup.

Light tokens are defined on `:root`; `[data-theme="dark"]` overrides the color
and shadow token values. Components must continue to consume semantic CSS
variables rather than branching on the active theme or introducing theme-local
color literals.

See the [UI Design System](../../cmd/web/frontend/docs/ui-design-system.md) for
the complete global color-token palette.

Examples:

- `cmd/web/frontend/apps/issue-tracker/src/components/layout/index.module.css`
- `cmd/web/frontend/apps/issue-tracker/src/features/issues/components/issues-view/index.module.css`

Do not add feature-specific class selectors to `cmd/web/frontend/packages/ui/src/globals.css`.
