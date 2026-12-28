# Web Frontend Design

This document defines the frontend ownership and placement rules for the
React/Vite application under `cmd/web/frontend`.

The goal is to keep routing, feature UI, app shell UI, and generic UI primitives
separate. New code should be placed by ownership first, then by reuse scope.

For visual tokens and component styling conventions, see
[ui-design-system.md](ui-design-system.md). For a browser-friendly visual
reference, open [ui-design-system.html](ui-design-system.html).

## Workspaces

Paths starting with `src/` and `index.html` below are relative to `apps/issue-tracker/`.
Import themes, primitives, sidebar, header and breadcrumb views from
`packages/ui/src/` through public paths such as `@tasq/ui/button`.
Shared UI must not import apps or business APIs. The app supplies the link
component, URLs, translated labels, search field and actions. Issue rows and
sorting belong to the feature. Adapters in `src/components/ui/` handle
attachment URLs and toast store subscriptions.

## Routing

Routes are declared manually in `src/App.tsx` with `react-router-dom`.

The `src/app/` tree is for route entry files. A route file may read route
parameters, use layout hooks, perform route-level data loading, and render a
feature component. Do not create `_components` directories under `src/app/`.

Use path parameters for scoped resources and detail pages:

- `/dashboard` lists issues across all projects.
- `/dashboard/dependencies` shows dependencies across projects as one graph or by connected group.
- `/dashboard/table` renders a paginated issue table across all projects.
- `/dashboard/stats` renders dashboard metrics and running agent summaries.
- `/projects/:projectKey/issues` lists issues for one project.
- `/projects/:projectKey/table` renders a paginated issue table for one project.
- `/projects/:projectKey` redirects to `/projects/:projectKey/issues`.
- `/projects/:projectKey/settings` renders Managed Project settings.
- `/projects/:projectKey/artifacts` lists project document artifacts in the Artifacts tab.
- `/projects/:projectKey/artifacts/:documentId` renders a standalone document page with a breadcrumb back to the list. The page edits the title and Markdown body through the project document API.
- `/issues/:id` renders an issue detail page.

## Top-Level Directories

Use these ownership boundaries when adding or moving frontend code:

```text
src/
  app/          route entry files only
  components/   app shell and adapters for shared components
  features/     page-level and domain-aware feature components
  lib/          API clients, generated types, i18n, stores, and shared runtime helpers
  mocks/        MSW handlers and fixture data for local/mock execution
  stories/      Storybook-only fixture builders and helpers
```

The dependency direction should stay simple:

- `src/app` may import from `components`, `features`, and `lib`.
- `src/features` may import from `components` and `lib`.
- `packages/ui/src` must stay domain-independent.
- `src/components/layout` may coordinate the app shell, navigation, modal slots,
  and layout-level context.

## Architecture Layers

Use these layers when deciding where frontend code belongs:

```text
src/app
src/components
src/features/<name>/components
  Presentation layer

src/features/<name>/hooks
  Application-oriented layer
  Owns UI state, use-case orchestration, and view-model creation.

src/features/<name>/context
  Application-oriented layer
  Owns feature-scoped state and providers.

src/features/<name>/api
  Repository / adapter layer
  Provides the feature-facing data access interface.
  Wraps src/lib/api.

src/lib/api
  Infrastructure layer
  Centralizes Orval-generated clients, HTTP, error handling, and the transport boundary.

src/lib/generated
  Generated infrastructure detail
  Feature code must not import this directly.
```

React hooks are React-dependent, so they are not a pure domain layer by
themselves. If pure domain rules grow inside a hook, extract those rules into
framework-independent functions or a feature-owned domain/model module before
they become hard to test.

## Component Shape

Use one React component per file. Components that own styles must live in a
directory with this shape:

```text
component-name/
  index.tsx
  index.module.css
  index.stories.tsx
```

Keep component-specific styles in `index.module.css`. Keep component-specific
tests, stories, helper types, and small helper functions next to the component
that owns them.

Shared non-component helpers may live next to the component directories, such
as `types.ts`, `format.ts`, or `rows.ts`, when they are owned by that feature or
component group.

## Route Entries

Route entries live under `src/app/**/page.tsx`.

They should stay thin. A route entry can:

- read route parameters;
- use layout-level data hooks;
- perform route-specific data loading;
- select the feature component to render;
- provide `Suspense` or route-level fallback behavior.

Route entries should not contain reusable UI sections, cards, tables, panels,
or domain presentation components. Put those in the matching feature directory.

## Feature Components

Feature components live under `src/features/<feature>/components/`.

Use feature directories for page-level views, domain-aware UI, and components
whose props or behavior are coupled to a product domain.

Current feature component groups include:

```text
features/
  dashboard/
    api/
    hooks/
    context/
    components/
      dashboard-view/
  issues/
    api/
    hooks/
    context/
    components/
      board/
      card/
      conversation-page/
      issue-detail-page/
      issues-view/
  projects/
    api/
    hooks/
    context/
    components/
      managed-project/
      settings-editor/
  settings/
    api/
    hooks/
    context/
    components/
      settings-view/
```

Each feature domain owns these subdirectories when the responsibility exists:

- `components/` for page-level and domain-aware React components;
- `hooks/` for feature-specific state, effects, and derived view-model hooks;
- `context/` for feature-scoped providers and context values;
- `api/` for feature-facing request wrappers around `src/lib/api`.

Do not create empty subdirectories only to match the template. Add `api`,
`hooks`, or `context` when the feature has code with that responsibility.
Feature page components may compose smaller feature components. Keep their
view-model helpers, tests, and stories in the same feature area.

API clients must come from `src/lib/api`, which owns the Orval-generated clients
under `src/lib/generated`. Do not hand-write endpoint clients inside a feature,
and do not import generated clients directly from feature code. Feature `api/`
modules may wrap `src/lib/api` functions to provide feature-specific names,
request composition, error mapping, or view-model conversion, but the HTTP
contract itself must stay generated and centralized in `src/lib/api`.

### Feature Placement Policy

Use the `code-react` guidance as the baseline for feature directories. Atomic
Design is a supporting lens, not a directory taxonomy. `atoms` and `molecules`
belong to the design-system layer only when they express visual style, variants,
layout, interaction state, and accessibility without domain language.

Place a component under `src/features/<feature>/components/` when any of these
are true:

- it receives issue, project, workflow, dashboard, or settings domain data;
- its props use domain terms such as status, priority, assignee, workflow, run,
  or frontmatter;
- it encodes domain-specific display rules or allowed user actions;
- it is a page-level view or section that belongs to one feature;
- it composes generic UI primitives into a product-specific experience.

Keep feature state and rendering responsibilities separate:

- route-level URL and loading concerns stay in `src/app/**/page.tsx`;
- feature view state and derived view models stay in the feature's `hooks/` or
  next to the owning component when they are component-local;
- feature-scoped providers stay in the feature's `context/`;
- feature-facing API adapters stay in the feature's `api/` and delegate to
  `src/lib/api`;
- reusable display-only UI with no domain vocabulary stays in
  `packages/ui/src`;
- API clients, generated types, i18n, stores, and runtime helpers stay in
  `src/lib`.

Do not promote a feature component into `packages/ui/src` just because it is
used twice. Promote it only when concrete reuse exists outside the feature and
the component can be expressed without product-domain props or behavior. If
props become broad, boolean-heavy, or difficult for the caller to understand,
keep the component feature-owned and extract only the domain-free primitive.

## Shared UI Components

Domain-independent UI primitives live under `packages/ui/src/`.

Use this directory for reusable UI that does not know about issue, project, or
dashboard domain concepts. Examples include:

```text
packages/ui/src/
  badge/
  button/
  context-menu/
  icon-proxy/
  markdown/
  modal/
  pannel-message/
  switch/
  toast/
```

Shared Markdown rendering belongs in `packages/ui/src/markdown/` because it is
used by multiple domains. Shared modal rendering belongs in
`packages/ui/src/modal/` because it provides a generic portal slot.

Do not place domain-specific labels, issue status transitions, project workflow
tables, or page-specific layout in `packages/ui/src`.

## Layout Components

Application shell and global navigation components live under
`src/components/layout/`.

This directory owns:

- the sidebar and header;
- layout shell composition;
- layout-level context and hooks;
- modal entry points for shell-level dialogs;
- route layout wrappers such as default, issue detail, and project layouts.

Feature views may be rendered inside the layout shell, but layout components
should not own feature-specific presentation.

### Theme ownership

`packages/ui/src/use-theme.ts` owns the runtime theme state for the
layout sidebar switch and applies the resolved value through `html[data-theme]`.
For the resolution order and the pre-mount/runtime synchronization contract, see
[UI Design System](ui-design-system.md).

## Managed Project

Global settings lists all projects including archives. Project settings shows preparation, available actions and effective values. PATCH only changed fields and send null to clear an override. Purge requires archiving first and confirming the project key.

## Storybook

Every React component under `src/components/**/index.tsx` and
`src/features/**/index.tsx` must have a matching `index.stories.tsx`.

Use Storybook titles that match ownership:

- `UI/...` for `packages/ui/src`.
- `Layout/...` for `src/components/layout`.
- `Features/<Feature>/...` for `src/features/<feature>`.

Use `src/stories/` for Storybook-only fixtures and builders. Do not import
Storybook helpers from production code.

Storybook static build output is generated under `storybook-static/` and must
not be committed.

## Standalone Auto OK Mock

`npm run dev:mock` includes three Auto OK examples in the Tasq project: issue #3
is ON at 2/5, #2 is OFF after five replies, and #9 is OFF after a resume failure.
The fixture histories include the corresponding automatic reply comments.

MSW simulates an accepted resume when an enabled issue becomes blocked, including
when Auto OK is enabled in a blocked card's action dropdown. It records automatic reply comments, increments
the count, and switches OFF on the fifth reply. Dependency-blocked
replies wait until a summary refresh finds their dependencies satisfied. The mock
also implements `POST /api/v1/issues/{id}/auto-ok-result` for claim, failure, and
idempotent result handling. Further confirmation checkpoints can be simulated by
PATCHing the issue to `blocked`; no Codex process runs in standalone mode.

Mock state is in memory and resets on page reload. The production persistence
contract is unchanged. HTTP workflow coverage lives in `src/mocks/auto-ok.test.ts`.

[Auto OK in the card dropdown](screenshots/auto-ok-mock-states.jpg) ·
[Dropdown after re-enabling and accepting its first reply](screenshots/auto-ok-mock-resumed.jpg)

## Optional orchestrator mock

The layout polls `GET /orchestrator/health` and fails closed unless its connected
orchestrator returns `{ "status": "ok" }`. Issue CRUD, comments, change
requests, explicit status updates, and Auto OK remain tracker data contracts and
do not change with orchestrator health. Execution UI controls (including Auto
OK and thread copy, runs, and conversations) appear only while health is
available and disappear again when it is lost.

## Project Agent tasks

Open **Agent tasks** at `/projects/:projectKey/tasks`. Use `/new` to create a
task or `/:taskId` to edit one. The route resolves the key to a numeric project
ID and resets the editor when the project or task changes.

Start the Web server with `-agent-url http://127.0.0.1:<port>` using the Agent
service port. Web strips `/agent` before forwarding API requests. Without this
option the proxy returns 503. Vite forwards the same prefix to Web.

Start now submits the current instant when saved. Other start times use the
browser’s local time. Repeat uses five numeric Cron fields in Agent local time.
The service supplies the read-only next run. To repeat a completed task, select
Repeat, enter Cron, enable the task and save. Deletion removes all run history
and is unavailable during execution.

In `npm run dev:mock`, changes last until reload. The mock uses a sample next
run one day after start for repeats. It does not evaluate Cron or execute tasks.

### Run controls and history

On a saved task, **Run saved task** queues the saved instructions. Save any
edits first. Only enabled tasks without an active run can start manually.
Cancel targets the active run, even when a newer scheduled run was skipped.
A queued run permits a confirmed session reset. A running one blocks reset.
Reset starts a fresh conversation on the next run and keeps previous runs.

Expand a run to read its local start and finish times, original instructions,
final answer and error. A dash marks a missing value. Skipped runs show the
reason and have no instruction snapshot. The list response includes these
details. While work is active, the view refreshes every three seconds.
Refresh also reloads the task and history after an error. Conflicts trigger
the same reload automatically. In mock mode manual runs stay queued until cancelled.
