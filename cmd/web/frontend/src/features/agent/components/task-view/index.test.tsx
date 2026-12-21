import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { Link, MemoryRouter, Route, Routes, useParams } from "react-router-dom";
import { afterAll, afterEach, beforeAll, expect, it, vi } from "vitest";
import type { AgentTask } from "@/lib/types";
import { taskHandlers } from "@/mocks/agent";
import { validCron } from "../../schedule";
import { TaskView } from "./index";

const server = setupServer();
const path = "/agent/api/v1/projects/1/tasks";
const task: AgentTask = {
  id: 7, project_id: 1, name: "Report", instruction: "Write notes",
  enabled: true, repeat: false, state: "completed", scheduled_at: null,
  started_at: "2026-12-20T10:30:15.123456Z", agent_id: 3, session: { id: 4, thread_id: null },
};

beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  server.resetHandlers();
  vi.restoreAllMocks();
});
afterAll(() => server.close());

function View() {
  const { project, taskId } = useParams();
  return <TaskView key={project + "/" + taskId} base={"/" + project} projectID={Number(project)} taskId={taskId} />;
}

function open(url = "/1", seed: AgentTask[] = []) {
  server.use(...taskHandlers(seed));
  render(<QueryClientProvider client={new QueryClient()}>
    <MemoryRouter initialEntries={[url]}>
      <Link to="/2">Other project</Link>
      <Routes><Route path="/:project/:taskId?" element={<View />} /></Routes>
    </MemoryRouter>
  </QueryClientProvider>);
}

const click = (name: string) => fireEvent.click(screen.getByText(name));
const fill = (label: string | RegExp, value: string) =>
  fireEvent.change(screen.getByLabelText(label), { target: { value } });

it.each([false, true])("creates and reloads a task (repeat=%s)", async repeat => {
  open();
  const fetchSpy = vi.spyOn(globalThis, "fetch");
  expect(screen.getByText("Loading tasks…")).toBeVisible();
  await screen.findByText("No tasks yet");
  click("New task");
  fill("Name", "Check");
  fill("Instructions", "Line one\nLine two");
  if (repeat) {
    click("Repeat");
    fill(/^Cron/, "60 9 * * *");
    click("Save");
    expect(screen.getByRole("alert")).toHaveTextContent("five Cron");
    fill(/^Cron/, "0 9 * * *");
    click("Start now");
    fill(/^Start \(/, "2027-01-01T11:30");
  }
  const before = Date.now();
  click("Save");
  await screen.findByRole("link", { name: "Check" });
  const post = fetchSpy.mock.calls.find(([, init]) => init?.method === "POST");
  expect(post?.[0]).toBe(path);
  const fields = JSON.parse(String(post?.[1]?.body));
  expect(fields).toEqual({
    name: "Check", instruction: "Line one\nLine two", enabled: true, repeat,
    started_at: repeat ? new Date("2027-01-01T11:30").toISOString() : expect.any(String),
    ...(repeat && { cron_formula: "0 9 * * *" }),
  });
  if (!repeat) {
    expect(Date.parse(fields.started_at)).toBeGreaterThanOrEqual(before);
    expect(Date.parse(fields.started_at)).toBeLessThanOrEqual(Date.now());
  }
  click("Check");
  expect(await screen.findByLabelText("Instructions")).toHaveValue("Line one\nLine two");
  expect(screen.getByLabelText("Repeat")).toHaveProperty("checked", repeat);
});

it("converts a completed task and preserves its exact start on edit", async () => {
  open("/1/7", [task]);
  const spy = vi.spyOn(globalThis, "fetch");
  await screen.findByText(/Completed/);
  fill("Instructions", "Revised");
  click("Repeat");
  fill(/^Cron/, "0 9 * * 1-5");
  click("Save");
  await screen.findByRole("link", { name: "Report" });
  const put = spy.mock.calls.find(([, init]) => init?.method === "PUT");
  expect(JSON.parse(String(put?.[1]?.body))).toEqual({
    name: "Report", instruction: "Revised", enabled: true, repeat: true,
    cron_formula: "0 9 * * 1-5", started_at: task.started_at,
  });
  expect(screen.getByText(/Idle/)).toBeVisible();
  click("Report");
  expect(await screen.findByLabelText("Instructions")).toHaveValue("Revised");
  click("Enabled");
  click("Save");
  expect(await screen.findByText(/Disabled/)).toBeVisible();
  expect(screen.getByText("—")).toBeVisible();
  click("Report");
  expect(await screen.findByLabelText("Enabled")).not.toBeChecked();
  click("Enabled");
  click("Save");
  expect(await screen.findByText(/Idle · Enabled/)).toBeVisible();
});

it("warns before deleting history and respects cancellation", async () => {
  open("/1/7", [task]);
  const confirm = vi.spyOn(window, "confirm").mockReturnValueOnce(false).mockReturnValue(true);
  await screen.findByText("Delete");
  click("Delete");
  expect(confirm).toHaveBeenCalledWith(expect.stringContaining("all run history"));
  click("Delete");
  expect(await screen.findByText("No tasks yet")).toBeVisible();
});

it("rejects deletion if execution started since opening", async () => {
  open("/1/7", [task]);
  vi.spyOn(window, "confirm").mockReturnValue(true);
  await screen.findByText("Delete");
  server.use(http.delete(path + "/7", () => HttpResponse.json({ code: "agent_running" }, { status: 409 })));
  click("Delete");
  expect(await screen.findByRole("alert")).toHaveTextContent("Cannot delete");
});

it("disables deletion during execution and isolates project data", async () => {
  open("/1/7", [{ ...task, state: "running", active_run_id: 5 }]);
  expect(await screen.findByText("Delete")).toBeDisabled();
  click("Other project");
  expect(screen.queryByDisplayValue("Write notes")).toBeNull();
  expect(await screen.findByText("No tasks yet")).toBeVisible();
});

it("shows a retry after a failed list request", async () => {
  server.use(http.get(path, () => new HttpResponse(null, { status: 503 }), { once: true }));
  render(<QueryClientProvider client={new QueryClient()}><MemoryRouter>
    <TaskView projectID={1} base="/1" />
  </MemoryRouter></QueryClientProvider>);
  expect(await screen.findByRole("alert")).toHaveTextContent("failed");
  server.use(...taskHandlers());
  click("Retry");
  expect(await screen.findByText("No tasks yet")).toBeVisible();
});

it("checks lists, bounds, ranges and steps", () => {
  expect(validCron("*/15 0,23 1-31 1,12 0-6")).toBe(true);
  for (const cron of ["* * *", "*/0 * * * *", "0 24 * * *", "0 1 0 * *", "0 1 * 13 *", "0 1 * * 7", "0 2-1 * * *"]) {
    expect(validCron(cron)).toBe(false);
  }
});
