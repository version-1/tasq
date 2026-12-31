import "@testing-library/jest-dom/vitest";
import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createMemoryRouter, MemoryRouter, RouterProvider } from "react-router-dom";
import type { TaskOverview } from "./lib/generated/agent";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { App } from "./App";

const projects = [
  { id: 1, key: "alpha", name: "Alpha" },
  { id: 2, key: "beta", name: "Beta" },
  { id: 3, key: "empty", name: "Empty" },
];
const first: TaskOverview = {
  id: 11, project: projects[0], name: "Report", repeat: true, enabled: true,
  cron_formula: "0 9 * * 1", started_at: "2026-12-01T09:00:00Z",
  state: "running", active_run_id: 55, scheduled_at: "2027-01-04T09:00:00Z",
  latest_result: { id: 50, status: "failed", finished_at: "2026-12-21T09:00:00Z" },
};
const tasks: TaskOverview[] = [
  first,
  {
    id: 12, project: projects[1], name: "Report", repeat: false, enabled: false,
    started_at: first.started_at, scheduled_at: null, state: "idle", latest_result: null,
  },
  { ...first, id: 13, name: "Audit", latest_result: null },
];

function serve(url: string) {
  if (url.endsWith("/schedule-preview")) return Promise.resolve(Response.json({
    started_at: first.started_at, scheduled_at: first.started_at,
    time_zone: "Asia/Tokyo", utc_offset_seconds: 32400,
  }));
  if (url === "/api/v1/projects") return Promise.resolve(Response.json(projects));
  if (url === "/api/v1/tasks") return Promise.resolve(Response.json(tasks));
  throw new Error(url);
}

beforeEach(() => {
  vi.stubGlobal("fetch", vi.fn(serve));
  vi.stubGlobal("matchMedia", () => ({
    matches: false, addEventListener: vi.fn(), removeEventListener: vi.fn(),
  }));
});

afterEach(() => {
  cleanup();
  localStorage.clear();
  vi.unstubAllGlobals();
});

function openPage(path: string) {
  return render(<MemoryRouter initialEntries={[path]}><App /></MemoryRouter>);
}

function sidebar() {
  return within(screen.getByRole("complementary"));
}

it("separates same-name tasks by owner and distinguishes active and previous runs", async () => {
  openPage("/");
  const table = within(await screen.findByRole("table"));
  const [alpha, beta] = table.getAllByRole("link", { name: "Report" });
  expect(await table.findAllByText("2027-01-04 18:00:00 Asia/Tokyo")).toHaveLength(2);
  expect(alpha).toHaveAttribute("href", "/projects/1/tasks/11");
  expect(beta).toHaveAttribute("href", "/projects/2/tasks/12");
  const running = within(alpha.closest("tr")!);
  for (const label of ["Alpha", "Running", "Failed", "Every Mon at 09:00", "Enabled"]) {
    expect(running.getByText(label)).toBeVisible();
  }
  expect(running.getByText("Failed").querySelector("time")).toHaveAttribute(
    "datetime", first.latest_result!.finished_at,
  );
  const idle = within(beta.closest("tr")!);
  for (const label of ["Beta", "Never run", "No next run", "Disabled", "Once"]) {
    expect(idle.getByText(label)).toBeVisible();
  }
  expect(table.getByText("No completed runs")).toBeVisible();
});

it("switches from a deep-linked project to an empty project and all tasks", async () => {
  openPage("/?project=2");
  expect(await screen.findByRole("link", { name: "Report" })).toHaveAttribute("href", "/projects/2/tasks/12");
  const globalNav = sidebar().getByRole("navigation", { name: "Navigation" });
  expect(within(globalNav).getByRole("link", { name: "All Tasks" })).toBeVisible();
  const projects = sidebar().getByRole("region", { name: "Projects" });
  expect(within(projects).queryByRole("button")).toBeNull();
  await userEvent.click(within(projects).getByText("Empty"));
  expect(screen.getByRole("status")).toHaveTextContent("No tasks yet");
  expect(screen.queryByRole("table")).toBeNull();
  await userEvent.click(sidebar().getByText("All Tasks"));
  expect(screen.getAllByRole("link", { name: "Report" })).toHaveLength(2);
});

it("distinguishes same-name projects by key before selecting one", async () => {
  const duplicate = { id: 4, key: "second", name: "Alpha" };
  vi.mocked(fetch).mockResolvedValueOnce(Response.json([...projects, duplicate]));
  openPage("/");
  expect(await sidebar().findByText("Alpha (alpha)")).toHaveAttribute("href", "/?project=1");
  await userEvent.click(sidebar().getByText("Alpha (second)"));
  expect(screen.getByRole("heading")).toHaveTextContent("Alpha (second)");
  expect(screen.getByRole("status")).toHaveTextContent("No tasks yet");
});

it("does not show unscoped data for an unknown project", async () => {
  openPage("/?project=404");
  expect(await screen.findByText("Project not found.")).toBeVisible();
  expect(screen.queryByRole("table")).toBeNull();
});

it("combines restored name and state filters and explains empty matches", async () => {
  openPage("/?q=REp&state=disabled");
  expect(await screen.findByRole("link", { name: "Report" })).toHaveAttribute("href", "/projects/2/tasks/12");
  await userEvent.selectOptions(screen.getByLabelText("State"), "running");
  expect(screen.getByRole("link", { name: "Report" })).toHaveAttribute("href", "/projects/1/tasks/11");
  expect(screen.queryByText("Audit")).toBeNull();
  await userEvent.type(screen.getByRole("searchbox"), "x");
  expect(screen.getByRole("status")).toHaveTextContent("No matching tasks");
});

it.each(["projects", "tasks"])("retries a failed %s request without reporting an empty list", async endpoint => {
  vi.mocked(fetch).mockImplementation(async url =>
    url === "/api/v1/" + endpoint ? Response.json({}, { status: 502 }) : serve(String(url)));
  openPage("/");
  expect(screen.getByRole("status")).toHaveTextContent("Loading");
  expect(await screen.findByRole("alert")).toHaveTextContent("Could not load");
  expect(screen.queryByRole("table")).toBeNull();
  vi.mocked(fetch).mockImplementation(url => serve(String(url)));
  await userEvent.click(screen.getByRole("button", { name: "Retry" }));
  expect(await screen.findByRole("table")).toBeVisible();
});

it("restores the project, search, state and scroll position on history back", async () => {
  const router = createMemoryRouter([{ path: "*", element: <App /> }]);
  const user = userEvent.setup();
  vi.stubGlobal("scrollTo", vi.fn());
  render(<RouterProvider router={router} />);
  await user.click(await sidebar().findByText("Alpha"));
  await user.type(screen.getByRole("searchbox"), "rep");
  await user.selectOptions(screen.getByLabelText("State"), "running");
  expect(router.state.location.search).toBe("?project=1&q=rep&state=running");
  vi.stubGlobal("scrollY", 412);
  await user.click(screen.getByRole("link", { name: "Report" }));
  expect(screen.getByRole("heading")).toHaveTextContent("Task #11");
  vi.stubGlobal("scrollY", 0);
  await router.navigate(-1);
  expect(await screen.findByRole("searchbox")).toHaveValue("rep");
  expect(screen.getByLabelText("State")).toHaveValue("running");
  expect(screen.getByRole("heading")).toHaveTextContent("Alpha");
  expect(window.scrollTo).toHaveBeenCalledWith(0, 412);
});

it("opens a task directly and navigates home without Issue Tracker Web", async () => {
  openPage("/projects/23/tasks/42");
  expect(screen.getByRole("heading")).toHaveTextContent("Task #42");
  const path = within(screen.getByRole("navigation", { name: "Breadcrumb" }));
  expect(path.getByText("Project #23")).toBeInTheDocument();
  expect(path.getByText("Task #42")).toHaveAttribute("aria-current", "page");
  await userEvent.click(path.getByRole("link", { name: "All Tasks" }));
  expect(screen.getByRole("heading")).toHaveTextContent("All Tasks");
});

it("restores language and theme when reopening the application", async () => {
  const page = openPage("/");
  await userEvent.selectOptions(screen.getByRole("combobox", { name: "Language" }), "ja");
  await userEvent.click(screen.getByRole("checkbox", { name: "ダークモード" }));
  page.unmount();
  openPage("/");
  expect(screen.getByRole("heading")).toHaveTextContent("すべてのタスク");
  expect(document.documentElement).toHaveAttribute("lang", "ja");
  expect(document.documentElement).toHaveAttribute("data-theme", "dark");
  expect(screen.getByRole("checkbox")).toBeChecked();
});

function serveUpdates() {
  const rows = tasks.map(task => ({ ...task }));
  const readErrors = new Set<number>();
  const errors = new Map<number, number>();
  const reads: number[] = [];
  const writes: { id: number; fields: unknown }[] = [];
  const state = { instruction: "line one\nline two", failRefresh: false, wait: Promise.resolve() };
  vi.mocked(fetch).mockImplementation(async (url, init) => {
    if (String(url).endsWith("/schedule-preview") && JSON.parse(String(init?.body)).cron_formula === "bad") {
      return Response.json({ code: "invalid_cron_formula" }, { status: 400 });
    }
    if (url === "/api/v1/tasks") {
      return state.failRefresh ? Response.json({}, { status: 503 }) : Response.json(rows);
    }
    const row = rows.find(task => url === `/api/v1/projects/${task.project.id}/tasks/${task.id}`);
    if (!row) return serve(String(url));
    const details = { ...row, project_id: row.project.id, instruction: state.instruction };
    if (init?.method !== "PUT") {
      reads.push(row.id);
      if (readErrors.has(row.id)) return Response.json({}, { status: 503 });
      return Response.json(details);
    }
    const fields = JSON.parse(String(init.body));
    writes.push({ id: row.id, fields });
    await state.wait;
    const status = errors.get(row.id);
    if (status) return Response.json({}, { status });
    row.enabled = fields.enabled;
    if (!row.enabled) row.scheduled_at = null;
    return Response.json({ ...details, ...fields });
  });
  return { errors, reads, writes, state, rows, readErrors };
}

const selectAll = () => screen.findByLabelText("Select all visible tasks");
const action = (name: string | RegExp) => screen.getByRole("button", { name });

it("updates selected rows and keeps instructions, schedule inputs and previous results", async () => {
  const { writes, state } = serveUpdates();
  openPage("/?project=1");
  await userEvent.click(await selectAll());
  await userEvent.click(action("Disable"));
  expect(await screen.findByText("Succeeded 2 · Failed 0")).toBeVisible();
  expect(writes.map(item => item.id).sort()).toEqual([11, 13]);
  expect(writes.find(item => item.id === 11)?.fields).toEqual({
    name: first.name, instruction: state.instruction, enabled: false,
    started_at: first.started_at, repeat: true, cron_formula: first.cron_formula,
  });
  const row = within(screen.getByRole("link", { name: "Report" }).closest("tr")!);
  expect(row.getByText("Disabled")).toBeVisible();
  expect(row.getByText("No next run")).toBeVisible();
  expect(row.getByText("Failed")).toBeVisible();
  expect(action("Disable")).toBeDisabled();
});

it("clears selections on search, state and project changes and skips empty selections", async () => {
  const { reads } = serveUpdates();
  openPage("/");
  await selectAll();
  await userEvent.click(action("Enable"));
  await userEvent.click(screen.getByLabelText("Select alpha / Report #11"));
  expect(await selectAll()).toBePartiallyChecked();
  await userEvent.type(screen.getByRole("searchbox"), "r");
  expect(action("Disable")).toBeDisabled();
  await userEvent.click(await selectAll());
  await userEvent.selectOptions(screen.getByLabelText("State"), "disabled");
  expect(action("Enable")).toBeDisabled();
  await userEvent.click(await selectAll());
  await userEvent.click(sidebar().getByText("Beta"));
  expect(action("Enable")).toBeDisabled();
  expect(reads).toEqual([]);
  await userEvent.click(await selectAll());
  await userEvent.click(action("Enable"));
  expect(await screen.findByText("Succeeded 1 · Failed 0")).toBeVisible();
  expect(reads).toEqual([12]);
  expect(screen.getByText("No matching tasks.")).toBeVisible();
});

it.each([
  { label: "Enable", enabled: true },
  { label: "Disable", enabled: false },
])("$label keeps successes after refresh and retries only failed tasks with their latest fields", async ({ label, enabled }) => {
  const { errors, reads, writes, state, rows } = serveUpdates();
  for (const row of rows) {
    if (row.project.id === 1) row.enabled = !enabled;
  }
  errors.set(13, 409);
  openPage("/?project=1");
  await userEvent.click(await selectAll());
  await userEvent.click(action(label));
  expect(await screen.findByText("Succeeded 1 · Failed 1")).toBeVisible();
  expect(screen.getByText(/Audit #13.*task changed/)).toBeVisible();
  expect(screen.getByLabelText<HTMLInputElement>("Enabled alpha / Report #11").checked).toBe(enabled);
  expect(screen.getByLabelText<HTMLInputElement>("Enabled alpha / Audit #13").checked).toBe(!enabled);
  expect(writes.map(item => item.id).sort()).toEqual([11, 13]);
  errors.clear();
  state.instruction = "edited since failure";
  await userEvent.click(action(/Retry visible failures/));
  expect(await screen.findByText("Succeeded 2 · Failed 0")).toBeVisible();
  expect(reads.sort()).toEqual([11, 13, 13]);
  expect(writes.map(item => item.id).sort()).toEqual([11, 13, 13]);
  expect(writes.at(-1)).toEqual({ id: 13, fields: expect.objectContaining({
    instruction: state.instruction, enabled,
  }) });
  expect(screen.queryByText(/Retry visible/)).toBeNull();
});

it("retries only the visible failure when a search keeps a success and hides another failure", async () => {
  const { errors, reads, writes, rows } = serveUpdates();
  rows[1].enabled = true;
  errors.set(12, 409);
  errors.set(13, 503);
  openPage("/");
  await userEvent.click(await selectAll());
  await userEvent.click(action("Disable"));
  expect(await screen.findByText("Succeeded 1 · Failed 2")).toBeVisible();

  await userEvent.type(screen.getByRole("searchbox"), "Report");
  expect(screen.getByLabelText("Enabled alpha / Report #11")).not.toBeChecked();
  expect(screen.getByLabelText("Enabled beta / Report #12")).toBeChecked();
  expect(screen.queryByLabelText("Enabled alpha / Audit #13")).toBeNull();

  errors.clear();
  const readsBeforeRetry = reads.length;
  const writesBeforeRetry = writes.length;
  await userEvent.click(action("Retry visible failures (1)"));
  expect(await screen.findByText("Succeeded 2 · Failed 1")).toBeVisible();
  expect(screen.getByLabelText("Enabled beta / Report #12")).not.toBeChecked();
  expect(reads.slice(readsBeforeRetry)).toEqual([12]);
  expect(writes.slice(writesBeforeRetry).map(item => item.id)).toEqual([12]);
  expect(writes.map(item => item.id).sort()).toEqual([11, 12, 12, 13]);
});

it("retains all failures through a failed refetch and retries only visible rows", async () => {
  const { errors, reads, state } = serveUpdates();
  errors.set(11, 400);
  errors.set(13, 503);
  openPage("/?project=1");
  await userEvent.click(await selectAll());
  state.failRefresh = true;
  await userEvent.click(action("Disable"));
  await screen.findByRole("alert");
  state.failRefresh = false;
  await userEvent.click(action("Retry"));
  expect(await screen.findByText("Succeeded 0 · Failed 2")).toBeVisible();
  expect(screen.getByText(/Report #11.*Check the task fields/)).toBeVisible();
  expect(screen.getByText(/Audit #13.*connection/)).toBeVisible();
  await userEvent.type(screen.getByRole("searchbox"), "Audit");
  errors.clear();
  await userEvent.click(action("Retry visible failures (1)"));
  expect(await screen.findByText("Succeeded 1 · Failed 1")).toBeVisible();
  expect(action(/Retry visible failures/)).toBeDisabled();
  expect(reads.sort()).toEqual([11, 13, 13]);
  await userEvent.clear(screen.getByRole("searchbox"));
  await userEvent.click(action(/Retry visible failures/));
  expect(await screen.findByText("Succeeded 2 · Failed 0")).toBeVisible();
  expect(reads.sort()).toEqual([11, 11, 13, 13]);
});

it("locks switches and bulk controls during a double click and updates only that row", async () => {
  const { state, reads, writes } = serveUpdates();
  let finish!: () => void;
  state.wait = new Promise(resolve => { finish = resolve; });
  openPage("/");
  await userEvent.click(await selectAll());
  const toggle = screen.getByLabelText("Enabled beta / Report #12");
  await userEvent.dblClick(within(toggle.closest("tr")!).getByText("Disabled"));
  expect(toggle).toBeDisabled();
  expect(action("Disable")).toBeDisabled();
  expect(await selectAll()).toBeDisabled();
  expect(screen.getByLabelText("Enabled alpha / Report #11")).toBeDisabled();
  finish();
  expect(await screen.findByText("Succeeded 1 · Failed 0")).toBeVisible();
  expect(reads).toEqual([12]);
  expect(writes).toHaveLength(1);
  expect(screen.getByLabelText("Enabled beta / Report #12")).toBeChecked();
});

it("does not open stale settings while a bulk update is pending or write unchanged rows", async () => {
  const { state, writes, reads } = serveUpdates();
  let finish!: () => void;
  state.wait = new Promise(resolve => { finish = resolve; });
  openPage("/");
  await userEvent.click(await selectAll());
  const enable = action("Enable");
  fireEvent.click(enable);
  fireEvent.click(enable);
  await userEvent.click(screen.getAllByRole("link", { name: "Report" })[1]);
  expect(screen.getByRole("status")).toHaveTextContent("Updating tasks");
  expect(reads.sort()).toEqual([11, 12, 13]);
  expect(writes.map(item => item.id)).toEqual([12]);
  finish();
  expect(await screen.findByLabelText("Enabled")).toBeChecked();
  expect(reads.sort()).toEqual([11, 12, 12, 13]);
});

const applyEdit = () => action("Apply to selected tasks");

async function editSelected() {
  openPage("/");
  await selectAll();
  expect(action("Bulk edit")).toBeDisabled();
  await userEvent.click(screen.getByLabelText("Select beta / Report #12"));
  await userEvent.click(screen.getByLabelText("Select alpha / Audit #13"));
  await userEvent.click(action("Bulk edit"));
  expect(screen.getByRole("heading", { name: "Bulk edit · Selected 2" })).toBeVisible();
}

it("preserves mixed names, schedules and enabled states when only instructions change", async () => {
  const { writes, rows } = serveUpdates();
  rows[1].started_at = "2027-02-03T10:00:00Z";
  await editSelected();
  expect(applyEdit()).toBeDisabled();
  await userEvent.click(screen.getByLabelText("Change instructions"));
  const field = screen.getByLabelText("Instructions");
  await userEvent.type(field, "  ");
  expect(applyEdit()).toBeDisabled();
  fireEvent.change(field, { target: { value: "Review\nresults" } });
  await userEvent.click(applyEdit());
  await screen.findByText("Succeeded 2 · Failed 0");
  expect(writes).toHaveLength(2);
  expect(writes).toContainEqual({ id: 12, fields: {
    name: "Report", instruction: "Review\nresults", enabled: false,
    repeat: false, started_at: rows[1].started_at,
  } });
  expect(writes).toContainEqual({ id: 13, fields: {
    name: "Audit", instruction: "Review\nresults", enabled: true,
    repeat: true, started_at: first.started_at, cron_formula: first.cron_formula,
  } });
});

it("retries only the failed bulk edit PUT and preserves the disabled task's other fields", async () => {
  const { errors, reads, writes, rows } = serveUpdates();
  const startedAt = "2027-02-03T10:00:00Z";
  rows[1].started_at = startedAt;
  errors.set(12, 409);
  await editSelected();
  await userEvent.click(screen.getByLabelText("Change instructions"));
  await userEvent.type(screen.getByLabelText("Instructions"), "Review results");
  await userEvent.click(applyEdit());

  await screen.findByText("Succeeded 1 · Failed 1");
  expect(screen.getByText(/Report #12.*task changed/)).toBeVisible();
  expect(reads.sort()).toEqual([12, 13]);
  expect(writes.map(item => item.id).sort()).toEqual([12, 13]);

  errors.delete(12);
  await userEvent.click(action("Retry visible failures (1)"));
  await screen.findByText("Succeeded 2 · Failed 0");
  expect(writes.map(item => item.id).sort()).toEqual([12, 12, 13]);
  expect(writes.at(-1)).toStrictEqual({ id: 12, fields: {
    name: "Report", instruction: "Review results", enabled: false,
    repeat: false, started_at: startedAt,
  } });
});

it("blocks invalid schedules and removes the previous cron when switching to once", async () => {
  const { writes, state, reads } = serveUpdates();
  await editSelected();
  await userEvent.click(screen.getByLabelText("Change schedule"));
  await userEvent.selectOptions(screen.getByLabelText("Frequency"), "custom");
  expect(applyEdit()).toBeDisabled();
  await userEvent.type(screen.getByPlaceholderText("0 9 * * *"), "bad");
  expect(applyEdit()).toBeDisabled();
  await screen.findByRole("alert");
  expect(applyEdit()).toBeDisabled();
  fireEvent.submit(screen.getByRole("form", { name: "Bulk edit" }));
  expect(reads).toEqual([]);
  await userEvent.selectOptions(screen.getByLabelText("Frequency"), "once");
  await screen.findByText(/First run from start time · 2026/);
  await userEvent.click(applyEdit());
  await screen.findByText("Succeeded 2 · Failed 0");
  expect(writes).toHaveLength(2);
  expect(writes.find(item => item.id === 13)?.fields).toStrictEqual({
    name: "Audit", instruction: state.instruction, enabled: true,
    repeat: false, started_at: first.started_at,
  });
});

it("reapplies the same name and explicit false only after a successful fresh read", async () => {
  const { writes, reads, readErrors, state, rows } = serveUpdates();
  readErrors.add(13);
  await editSelected();
  await userEvent.click(screen.getByLabelText("Change name"));
  expect(applyEdit()).toBeDisabled();
  await userEvent.type(screen.getByLabelText("Name"), "Shared");
  await userEvent.click(screen.getByLabelText("Change enabled state"));
  await userEvent.selectOptions(screen.getByRole("combobox", { name: "Enabled" }), "false");
  await userEvent.click(applyEdit());
  await screen.findByText("Succeeded 1 · Failed 1");
  expect(writes.map(item => item.id)).toEqual([12]);
  readErrors.clear();
  state.instruction = "changed elsewhere";
  rows[2].cron_formula = "0 10 * * 2";
  await userEvent.click(action("Retry visible failures (1)"));
  await screen.findByText("Succeeded 2 · Failed 0");
  expect(reads.sort()).toEqual([12, 13, 13]);
  expect(writes.map(item => item.id)).toEqual([12, 13]);
  expect(writes[1].fields).toStrictEqual({
    name: "Shared", instruction: state.instruction, enabled: false,
    started_at: first.started_at, repeat: true, cron_formula: rows[2].cron_formula,
  });
});

it("ignores unchecked fields and discards the draft on filter changes", async () => {
  const { reads } = serveUpdates();
  await editSelected();
  await userEvent.click(screen.getByLabelText("Change enabled state"));
  expect(applyEdit()).toBeEnabled();
  await userEvent.click(screen.getByLabelText("Change enabled state"));
  expect(applyEdit()).toBeDisabled();
  await userEvent.type(screen.getByRole("searchbox"), "Audit");
  expect(screen.queryByRole("form")).toBeNull();
  expect(action("Bulk edit")).toBeDisabled();
  expect(reads).toEqual([]);
});
