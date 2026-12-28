import "@testing-library/jest-dom/vitest";
import { cleanup, render, screen, within } from "@testing-library/react";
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
  return within(screen.getByRole("navigation", { name: "Navigation" }));
}

it("separates same-name tasks by owner and distinguishes active and previous runs", async () => {
  openPage("/");
  const table = within(await screen.findByRole("table"));
  const [alpha, beta] = table.getAllByRole("link", { name: "Report" });
  expect(await table.findAllByText("2027-01-04 18:00:00 Asia/Tokyo")).toHaveLength(2);
  expect(alpha).toHaveAttribute("href", "/projects/1/tasks/11");
  expect(beta).toHaveAttribute("href", "/projects/2/tasks/12");
  const running = within(alpha.closest("tr")!);
  for (const label of ["Alpha", "Running", "Failed", "0 9 * * 1", "Enabled"]) {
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
  await userEvent.click(sidebar().getByText("Empty"));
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
