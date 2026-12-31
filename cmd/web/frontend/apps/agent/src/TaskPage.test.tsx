import "@testing-library/jest-dom/vitest";
import { act, cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter, useNavigate } from "react-router-dom";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { App } from "./App";
import { taskLabels } from "./lib/taskLabels";
import type { Task } from "./lib/tasks";

const path = "/projects/1/tasks/11";
const url = "/api/v1" + path;
const time = "2026-12-01T09:00:00Z";
const project = { id: 1, name: "Alpha", key: "alpha" };
const initial: Task = {
  id: 11, project_id: 1, agent_id: 3, name: "Report", instruction: "Saved instructions",
  enabled: true, state: "idle", started_at: time, scheduled_at: null, repeat: false,
  session: { id: 4, thread_id: "old" },
};
let task: Task;
const run = { task_id: 11, trigger: "manual", created_at: time, started_at: time, finished_at: time };
const rows = [
  { ...run, id: 55, status: "failed", error: "Agent offline", instruction: "Previous request" },
  { ...run, id: 54, status: "succeeded", final_answer: "All clear", instruction: "Earlier request" },
];
const request = vi.fn(async (endpoint: string, options: RequestInit) => {
  if (endpoint === "/api/v1/projects") return Response.json([project]);
  if (endpoint === "/api/v1/tasks") return Response.json([]);
  if (endpoint === "/api/v1/projects/1/tasks" || (endpoint === url && options.method === "PUT")) {
    task = { ...initial, ...JSON.parse(String(options.body)) };
    return Response.json(task, { status: options.method === "PUT" ? 200 : 201 });
  }
  if (endpoint === url && options.method === "DELETE") return new Response(null, { status: 204 });
  if (endpoint === url) return Response.json(task);
  if (endpoint === url + "/runs" && options.method === "GET") return Response.json(rows);
  if (endpoint === url + "/runs") return Response.json({}, { status: 202 });
  if (endpoint === url + "/session/reset" || endpoint === url + "/runs/77/cancel") return Response.json({});
  throw new Error(endpoint);
});

const preview = (started_at = time) => Response.json({
  started_at, scheduled_at: started_at, time_zone: "Asia/Tokyo", utc_offset_seconds: 32400,
});

beforeEach(() => {
  task = initial;
  vi.stubGlobal("fetch", (endpoint: string, options: RequestInit) => {
    if (!endpoint.endsWith("/schedule-preview")) return request(endpoint, options);
    const { started_at = time } = JSON.parse(String(options.body));
    return Promise.resolve(preview(started_at));
  });
  vi.stubGlobal("matchMedia", () => ({
    matches: false, addEventListener: vi.fn(), removeEventListener: vi.fn(),
  }));
  vi.stubGlobal("confirm", vi.fn(() => true));
});
afterEach(() => {
  cleanup();
  vi.useRealTimers();
  vi.unstubAllGlobals();
  request.mockReset();
});

function open(route = path) {
  render(<MemoryRouter initialEntries={[route]}><App /></MemoryRouter>);
}
const button = (name: string) => screen.getByRole("button", { name });
async function history() {
  await userEvent.click(await screen.findByRole("link", { name: "Run history" }));
  await screen.findByText(/#55/);
}

it.each([{ project_id: 2 }, { id: 22 }])("rejects a mismatched detail response %o", async mismatch => {
  task = { ...initial, ...mismatch };
  open();
  expect(await screen.findByRole("alert")).toBeVisible();
  expect(screen.queryByRole("link", { name: "Run history" })).toBeNull();
  expect(screen.queryByRole("textbox")).toBeNull();
});

it.each(["/projects/2/tasks/11", "/projects/1/tasks/0", "/projects/1/tasks/1e2"])(
  "rejects invalid scope %s before loading a task", async route => {
    open(route);
    expect(await screen.findByRole("alert")).toBeVisible();
    expect(request).toHaveBeenCalledTimes(2);
  },
);

it.each([false, true])("creates one task with enabled=%s and displays its saved values", async enabled => {
  open("/?project=1");
  await userEvent.click(await screen.findByRole("link", { name: "New task" }));
  expect(screen.getByLabelText("Enabled")).not.toBeChecked();
  if (enabled) await userEvent.click(screen.getByLabelText("Enabled"));
  await userEvent.type(screen.getByLabelText("Name"), " Weekly ");
  await userEvent.type(screen.getByLabelText("Instructions"), "Summarize");
  await userEvent.click(button("Save"));
  expect(await screen.findByRole("link", { name: "Settings" })).toHaveAttribute("aria-current", "page");
  expect(screen.getByLabelText("Name")).toHaveValue("Weekly");
  expect(task.enabled).toBe(enabled);
  expect(request.mock.calls.filter(([, options]) => options.method === "POST")).toHaveLength(1);
});

const invalidCron = () => Response.json({ code: "invalid_cron_formula" }, { status: 400 });

async function openWithPendingCron(responses: Record<string, () => Response> = {}) {
  vi.useFakeTimers({ toFake: ["Date"], now: new Date("2026-11-30T00:00:00Z") });
  const original = "0,30 9-17 * * 1-5";
  task = { ...initial, repeat: true, cron_formula: original };
  const serve = fetch;
  let finish!: (response: Response) => void;
  vi.stubGlobal("fetch", (endpoint: string, options: RequestInit) => {
    if (endpoint.endsWith("/schedule-preview")) {
      const { cron_formula } = JSON.parse(String(options.body));
      if (cron_formula === original) return new Promise<Response>(resolve => { finish = resolve; });
      if (responses[cron_formula]) return Promise.resolve(responses[cron_formula]());
    }
    return serve(endpoint, options);
  });

  open();
  await waitFor(() => expect(finish).toBeDefined());
  return (response: Response) => act(async () => finish(response));
}

it.each([
  { outcome: "success", respond: () => preview("2026-12-02T00:00:00Z") },
  { outcome: "400", respond: invalidCron },
])("saves a one-off time after a late Cron $outcome", async ({ respond }) => {
  const finishCron = await openWithPendingCron();
  await userEvent.selectOptions(screen.getByLabelText("Frequency"), "once");
  fireEvent.change(screen.getByLabelText("Start time"), { target: { value: "2026-12-03T00:45" } });
  const firstRun = "First run from start time · 2026-12-03 00:45:00 Asia/Tokyo";
  await screen.findByText(firstRun);
  await finishCron(respond());

  expect(screen.getByText(firstRun)).toBeVisible();
  expect(screen.queryByRole("alert")).toBeNull();
  expect(button("Save")).toBeEnabled();
  await userEvent.click(button("Save"));
  await screen.findByText("Saved.");
  const writes = request.mock.calls.filter(([endpoint, options]) => endpoint === url && options.method === "PUT");
  expect(writes).toHaveLength(1);
  const body = JSON.parse(String(writes[0][1].body));
  expect(body).toMatchObject({ repeat: false, started_at: "2026-12-02T15:45:00.000Z" });
  expect(body).not.toHaveProperty("cron_formula");
});

it("keeps a failed Cron preview after a late success and saves only the corrected formula", async () => {
  const invalid = "0 0 31 2 *";
  const corrected = "15 10 * * 1-5";
  const rejectInvalid = vi.fn(invalidCron);
  const finishOriginal = await openWithPendingCron({
    [invalid]: rejectInvalid,
    [corrected]: () => preview("2026-12-02T01:15:00Z"),
  });
  const cron = screen.getByLabelText(/Cron/);
  fireEvent.change(cron, { target: { value: invalid } });
  expect(await screen.findByRole("alert")).toHaveTextContent(taskLabels.en.badCron);
  expect(rejectInvalid).toHaveBeenCalled();
  await finishOriginal(preview("2026-12-02T00:00:00Z"));

  expect(screen.getByRole("alert")).toHaveTextContent(taskLabels.en.badCron);
  expect(screen.queryByText(/2026-12-02 09:00:00/)).toBeNull();
  expect(button("Save")).toBeDisabled();
  const writes = () => request.mock.calls.filter(([, options]) => options.method === "PUT");
  fireEvent.submit(button("Save").closest("form")!);
  expect(writes()).toHaveLength(0);

  fireEvent.change(cron, { target: { value: corrected } });
  await screen.findByText(/2026-12-02 10:15:00/);
  expect(screen.queryByRole("alert")).toBeNull();
  await userEvent.click(button("Save"));
  await screen.findByText("Saved.");
  expect(writes()).toHaveLength(1);
  expect(JSON.parse(String(writes()[0][1].body))).toMatchObject({ repeat: true, cron_formula: corrected });
});

it("opens history directly and preserves the filtered project URL across header links", async () => {
  const listSearch = "?project=1&q=rep&state=idle";
  render(
    <MemoryRouter initialEntries={[{ pathname: path, search: "?tab=history", state: { listSearch } }]}>
      <App />
    </MemoryRouter>,
  );
  expect(await screen.findByRole("heading", { level: 1, name: "Report" })).toBeVisible();
  const historyLink = screen.getByRole("link", { name: "Run history" });
  expect(historyLink).toHaveAttribute("aria-current", "page");
  expect(historyLink).toHaveAttribute("href", path + "?tab=history");
  expect(await screen.findByText(/#55/)).toBeVisible();
  expect(screen.queryByRole("button", { name: "Copy task" })).toBeNull();
  await userEvent.click(screen.getByRole("link", { name: "Settings" }));
  expect(button("Copy task")).toBeVisible();
  const breadcrumb = within(screen.getByRole("navigation", { name: "Breadcrumb" }));
  expect(breadcrumb.getByRole("link", { name: "Alpha" })).toHaveAttribute("href", "/" + listSearch);
});

it("leaves the copy form when browser navigation returns to history", async () => {
  function Navigation() {
    const navigate = useNavigate();
    return <>
      <button onClick={() => navigate(-1)}>Back</button>
      <button onClick={() => navigate(1)}>Forward</button>
    </>;
  }
  render(<MemoryRouter initialEntries={[path + "?tab=history", path]}><Navigation /><App /></MemoryRouter>);
  await userEvent.click(await screen.findByRole("button", { name: "Copy task" }));
  expect(button("Back to original task")).toBeVisible();
  await userEvent.click(button("Back"));
  expect(await screen.findByText(/#55/)).toBeVisible();
  await userEvent.click(button("Forward"));
  expect(screen.getByRole("link", { name: "Settings" })).toHaveAttribute("aria-current", "page");
  expect(button("Copy task")).toBeVisible();
});

it("keeps the draft across tabs and runs only the saved task", async () => {
  open();
  await userEvent.type(await screen.findByLabelText("Instructions"), " draft");
  await history();
  await userEvent.click(button("Run saved task"));
  expect(request).toHaveBeenCalledWith(url + "/runs", expect.objectContaining({ method: "POST" }));
  expect(request.mock.calls.find(([, options]) => options.method === "POST")?.[1].body).toBeUndefined();
  await userEvent.click(screen.getByRole("link", { name: "Settings" }));
  expect(screen.getByLabelText("Instructions")).toHaveValue("Saved instructions draft");
  await userEvent.click(button("Save"));
  expect(await screen.findByText("Saved.")).toBeVisible();
  expect(task.instruction).toBe("Saved instructions draft");
  expect(task.started_at).toBe(time);
});

it("can dismiss deletion, then confirm and return to the project", async () => {
  open();
  vi.mocked(confirm).mockReturnValueOnce(false);
  await userEvent.click(await screen.findByRole("button", { name: "Delete" }));
  expect(confirm).toHaveBeenCalledWith(expect.stringContaining("Report"));
  expect(request.mock.calls.some(([, options]) => options.method === "DELETE")).toBe(false);
  await userEvent.click(button("Delete"));
  expect(await screen.findByRole("searchbox")).toBeVisible();
  expect(request).toHaveBeenCalledWith(url, expect.objectContaining({ method: "DELETE" }));
});

it("blocks manual execution even after an unsaved enable", async () => {
  task = { ...initial, enabled: false };
  open();
  await userEvent.click(await screen.findByLabelText("Enabled"));
  await history();
  expect(button("Run saved task")).toBeDisabled();
});

it.each(["queued", "running"] as const)("cancels the active %s run", async state => {
  task = { ...initial, state, active_run_id: 77 };
  open();
  await history();
  expect(button("Run saved task")).toBeDisabled();
  await userEvent.click(button("Cancel run"));
  expect(request).toHaveBeenCalledWith(url + "/runs/77/cancel", expect.objectContaining({ method: "POST" }));
});

it("confirms reset and retains snapshots, answers and errors", async () => {
  open();
  await history();
  await userEvent.click(screen.getByText(/#55/));
  await userEvent.click(screen.getByText(/#54/));
  vi.mocked(confirm).mockReturnValueOnce(false);
  await userEvent.click(button("Reset session"));
  expect(request.mock.calls.some(([endpoint]) => endpoint.endsWith("/reset"))).toBe(false);
  await userEvent.click(button("Reset session"));
  expect(await screen.findByText("Session reset.")).toBeVisible();
  expect(request).toHaveBeenCalledWith(url + "/session/reset", expect.objectContaining({ method: "POST" }));
  for (const value of ["Previous request", "Agent offline", "All clear"]) {
    expect(screen.getByText(value)).toBeVisible();
  }
});

it("displays a conflict without losing edits", async () => {
  open();
  await userEvent.type(await screen.findByLabelText("Name"), " revised");
  request.mockResolvedValueOnce(Response.json({}, { status: 409 }));
  await userEvent.click(button("Save"));
  expect(await screen.findByRole("alert")).toHaveTextContent("task changed");
  expect(screen.getByLabelText("Name")).toHaveValue("Report revised");
});

it("recovers from a failed history request", async () => {
  open();
  const tab = await screen.findByRole("link", { name: "Run history" });
  request.mockResolvedValueOnce(Response.json(task)).mockRejectedValueOnce(new Error("offline"));
  await userEvent.click(tab);
  expect(await screen.findByRole("alert")).toHaveTextContent("Could not load run history");
  await userEvent.click(button("Refresh"));
  await waitFor(() => expect(screen.queryByRole("alert")).toBeNull());
  expect(await screen.findByText(/#55/)).toBeVisible();
});

it.each([false, true])("handles changed schedules with dirty=%s and updates the list", async dirty => {
  open();
  const name = await screen.findByLabelText("Name");
  if (dirty) await userEvent.type(name, " draft");
  task = { ...initial, repeat: true, cron_formula: "0 9 * * 1" };
  await history();
  await userEvent.click(screen.getByRole("link", { name: "Settings" }));
  if (dirty) {
    expect(button("Save")).toBeDisabled();
    expect(screen.getByLabelText("Name")).toHaveValue("Report draft");
    await userEvent.click(button("Discard edits and load latest settings"));
  }
  expect(screen.getByLabelText("Frequency")).toHaveValue("weekly");
  expect(screen.getByLabelText("Weekday")).toHaveValue("1");
  expect(screen.getByLabelText("Time")).toHaveValue("09:00");
  await userEvent.click(within(screen.getByRole("navigation", { name: "Breadcrumb" })).getByRole("link", { name: "Alpha" }));
  await screen.findByRole("searchbox");
  expect(request.mock.calls.filter(([endpoint]) => endpoint === "/api/v1/tasks")).toHaveLength(2);
});

it("prevents another run while the updated task is loading", async () => {
  open();
  await history();
  let finish!: (response: Response) => void;
  const next = new Promise<Response>(resolve => { finish = resolve; });
  request.mockResolvedValueOnce(Response.json({}, { status: 202 })).mockReturnValueOnce(next);
  await userEvent.click(button("Run saved task"));
  expect(button("Run saved task")).toBeDisabled();
  finish(Response.json({ ...task, state: "queued", active_run_id: 77 }));
  await waitFor(() => expect(button("Cancel run")).toBeEnabled());
  expect(button("Run saved task")).toBeDisabled();
});

it("rejects history returned for a different task", async () => {
  open();
  const tab = await screen.findByRole("link", { name: "Run history" });
  request.mockResolvedValueOnce(Response.json(task))
    .mockResolvedValueOnce(Response.json([{ ...rows[0], task_id: 12 }]));
  await userEvent.click(tab);
  expect(await screen.findByRole("alert")).toHaveTextContent("Could not load run history");
  expect(screen.queryByText("Previous request")).toBeNull();
});

function destinations() {
  const projects = [project, { id: 2, name: "Beta", key: "beta" }, { id: 3, name: "Gamma", key: "gamma" }];
  const saved = new Map([[url, task]]);
  const posts: number[] = [];
  const created: number[] = [];
  const responses = new Map<number, (create: () => Response) => Response | Promise<Response>>();
  request.mockImplementation(async (endpoint, options) => {
    if (endpoint === "/api/v1/projects") return Response.json(projects);
    if (endpoint === "/api/v1/tasks") return Response.json([]);
    const existing = saved.get(endpoint);
    if (existing) {
      const value = options.method === "PUT" ? { ...existing, ...JSON.parse(String(options.body)) } : existing;
      saved.set(endpoint, value);
      return Response.json(value);
    }
    const owner = projects.find(item => endpoint === `/api/v1/projects/${item.id}/tasks`);
    if (!owner || options.method !== "POST") throw new Error(endpoint);
    posts.push(owner.id);
    const create = () => {
      const value = { ...initial, ...JSON.parse(String(options.body)), id: 20 + owner.id, project_id: owner.id };
      saved.set(endpoint + "/" + value.id, value);
      created.push(owner.id);
      return Response.json(value, { status: 201 });
    };
    return responses.get(owner.id)?.(create) ?? create();
  });
  return { saved, posts, created, responses };
}

async function newTask() {
  open("/projects/1/tasks/new");
  await userEvent.type(await screen.findByLabelText("Name"), "Daily");
  await userEvent.type(screen.getByLabelText("Instructions"), "Review");
  await waitFor(() => expect(button("Save")).toBeEnabled());
}

it("requires a destination and creates once per selected project with explicit enablement", async () => {
  const { posts, saved } = destinations();
  await newTask();
  expect(screen.getByLabelText("Alpha")).toBeChecked();
  await userEvent.click(screen.getByLabelText("Alpha"));
  expect(button("Save")).toBeDisabled();
  await userEvent.click(button("Save"));
  expect(posts).toEqual([]);
  for (const name of ["Beta", "Gamma", "Enabled"]) await userEvent.click(screen.getByLabelText(name));
  await userEvent.dblClick(button("Save"));
  expect(await screen.findByText(/Beta.*#22/)).toBeVisible();
  expect(posts).toEqual([2, 3]);
  for (const id of [2, 3]) {
    expect(saved.get(`/api/v1/projects/${id}/tasks/${20 + id}`)).toMatchObject({
      name: "Daily", instruction: "Review", enabled: true, started_at: time, repeat: false,
    });
  }
});

it("copies saved settings to the same and another project and edits only one copy", async () => {
  task = { ...initial, repeat: true, cron_formula: "0 9 * * 1-5" };
  const { saved, posts } = destinations();
  open();
  await userEvent.type(await screen.findByLabelText("Instructions"), " draft");
  await userEvent.click(button("Copy task"));
  expect(screen.queryByRole("checkbox", { name: "Enabled" })).toBeNull();
  expect(screen.getByRole("textbox", { name: "Instructions" })).toHaveValue(initial.instruction);
  expect(screen.getByRole("combobox", { name: "Frequency" })).toHaveValue("weekdays");
  await userEvent.click(screen.getByLabelText("Beta"));
  await waitFor(() => expect(button("Copy task")).toBeEnabled());
  await userEvent.click(button("Copy task"));
  const copy = await screen.findByText(/Alpha.*#21/);
  expect(posts).toEqual([1, 2]);
  const requests = request.mock.calls.filter(([, options]) => options.method === "POST");
  expect(requests).toHaveLength(2);
  for (const [, options] of requests) {
    expect(JSON.parse(String(options.body))).toEqual({
      name: initial.name, instruction: initial.instruction, enabled: false,
      started_at: time, repeat: true, cron_formula: task.cron_formula,
    });
  }
  await userEvent.click(copy);
  await userEvent.type(await screen.findByLabelText("Name"), " edited");
  await waitFor(() => expect(button("Save")).toBeEnabled());
  await userEvent.click(button("Save"));
  await screen.findByText("Saved.");
  expect(saved.get("/api/v1/projects/1/tasks/21")?.name).toBe("Report edited");
  expect(saved.get("/api/v1/projects/2/tasks/22")?.name).toBe("Report");
  expect(saved.get(url)).toEqual(task);
});

it.each([
  ["lost response", (create: () => Response) => { create(); throw new TypeError("offline"); }, [3, 1]],
  ["server failure", () => Response.json({}, { status: 500 }), [1]],
  ["wrong project", () => Response.json(initial, { status: 201 }), [1]],
  ["invalid JSON", () => new Response("{", { status: 201 }), [1]],
] as const)("retries only explicit rejections alongside a %s", async (_, fail, beforeRetry) => {
  const { posts, created, responses } = destinations();
  const alpha = Promise.withResolvers<void>();
  responses.set(1, async create => { await alpha.promise; return create(); });
  responses.set(2, () => Response.json({}, { status: 400 }));
  responses.set(3, fail);
  await newTask();
  for (const name of ["Beta", "Gamma"]) await userEvent.click(screen.getByLabelText(name));
  await userEvent.click(button("Save"));
  await waitFor(() => expect(posts).toEqual([1, 2, 3]));
  alpha.resolve();
  expect(await screen.findByText(/Alpha.*#21/)).toBeVisible();
  expect(within(screen.getByText(/Check the task fields/)).getByRole("link", { name: "Beta" }))
    .toHaveAttribute("href", "/?project=2");
  function expectGammaUncertain() {
    const gamma = within(screen.getByText(/Creation uncertain/)).getByRole("link", { name: "Gamma" });
    expect(gamma).toHaveAttribute("href", "/?project=3");
    expect(gamma).toBeVisible();
    expect(screen.queryByText(/Gamma.*#23/)).toBeNull();
  }
  expectGammaUncertain();
  expect(created).toEqual(beforeRetry);
  expect(button("Save")).toBeDisabled();
  responses.clear();
  await userEvent.click(button("Retry failed destinations (1)"));
  expect(await screen.findByText(/Beta.*#22/)).toBeVisible();
  expect(posts).toEqual([1, 2, 3, 2]);
  expect(screen.queryByText(/Retry failed destinations/)).toBeNull();
  expectGammaUncertain();
  expect(button("Save")).toBeDisabled();
  expect(created).toEqual([...beforeRetry, 2]);
});

it("keeps a single lost response locked until the user checks the list", async () => {
  const { posts, responses } = destinations();
  responses.set(1, () => { throw new TypeError("offline"); });
  await newTask();
  await userEvent.click(button("Save"));
  await screen.findByText(/Creation uncertain/);
  expect(button("Save")).toBeDisabled();
  expect(screen.queryByText(/Retry failed destinations/)).toBeNull();
  expect(posts).toEqual([1]);
});
