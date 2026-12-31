import "@testing-library/jest-dom/vitest";
import { act, cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, vi } from "vitest";
import type { Task } from "../../../../lib/tasks";
import { taskLabels } from "../../../../lib/taskLabels";
import { TaskEditor } from ".";

const time = "2026-12-31T16:15:00Z";
const task: Task = {
  id: 1, project_id: 7, agent_id: 3, name: "Report", instruction: "Summarize",
  session: { id: 4, thread_id: null }, enabled: true, state: "idle", started_at: time, scheduled_at: time, repeat: false,
};
const preview = (scheduled_at = time, started_at = time) => Response.json({
  started_at, scheduled_at, time_zone: "Asia/Tokyo", utc_offset_seconds: 32400,
});
const save = () => screen.getByRole("button", { name: "Save" });
const frequency = () => screen.getByLabelText("Frequency");

function setup(initial = task) {
  const request = vi.fn(async (_url: string, options: RequestInit) => {
    const { started_at } = JSON.parse(String(options.body));
    return preview(started_at, started_at);
  });
  vi.stubGlobal("fetch", request);
  const onSave = vi.fn();
  const view = (task: Task) => <TaskEditor key={task.started_at} project={7} task={task}
    text={taskLabels.en} locked={false} onSave={onSave} onDelete={vi.fn()} />;
  const { rerender } = render(view(initial));
  return { request, onSave, reopen: (saved: Task) => rerender(view(saved)) };
}

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

it("edits, saves and reopens a service date across midnight", async () => {
  const { request, onSave, reopen } = setup();
  await screen.findByText("Agent time zone · Asia/Tokyo");
  expect(screen.getByLabelText("Start time")).toHaveValue("2027-01-01T01:15");
  fireEvent.change(screen.getByLabelText("Start time"), { target: { value: "2027-01-02T00:45" } });
  expect(save()).toBeDisabled();
  await screen.findByText(/First run from start time · 2027-01-02 00:45:00 Asia\/Tokyo/);
  await userEvent.click(save());
  const fields = onSave.mock.calls[0][0];
  expect(fields.started_at).toBe("2027-01-01T15:45:00.000Z");
  expect(request).toHaveBeenLastCalledWith("/api/v1/projects/7/tasks/schedule-preview",
    expect.objectContaining({ body: JSON.stringify({ repeat: false, started_at: fields.started_at }) }));
  reopen({ ...task, ...fields });
  await waitFor(() => expect(screen.getByLabelText("Start time")).toHaveValue("2027-01-02T00:45"));
});

it("preserves a complex expression and drops it entirely when switching to once", async () => {
  const cron_formula = "0,30 9-17 * * 1-5";
  const { onSave } = setup({ ...task, repeat: true, cron_formula });
  expect(frequency()).toHaveValue("custom");
  expect(screen.getByLabelText(/Cron/)).toHaveValue(cron_formula);
  await waitFor(() => expect(save()).toBeEnabled());
  await userEvent.click(save());
  expect(onSave.mock.calls[0][0]).toMatchObject({ repeat: true, cron_formula });
  await userEvent.selectOptions(frequency(), "once");
  await userEvent.click(save());
  expect(onSave.mock.calls[1][0]).toMatchObject({ repeat: false });
  expect(onSave.mock.calls[1][0]).not.toHaveProperty("cron_formula");
});

it("blocks invalid expressions and recovers after a failed preview", async () => {
  const { request, onSave } = setup();
  await waitFor(() => expect(save()).toBeEnabled());
  await userEvent.selectOptions(frequency(), "custom");
  expect(save()).toBeDisabled();
  request.mockResolvedValueOnce(Response.json({ code: "invalid_cron_formula" }, { status: 400 }));
  fireEvent.change(screen.getByLabelText(/Cron/), { target: { value: "0 0 31 2 *" } });
  expect(await screen.findByRole("alert")).toHaveTextContent(taskLabels.en.badCron);
  fireEvent.submit(save().closest("form")!);
  expect(onSave).not.toHaveBeenCalled();
  request.mockRejectedValueOnce(new Error("offline"));
  await userEvent.selectOptions(frequency(), "daily");
  await userEvent.click(await screen.findByRole("button", { name: "Retry" }));
  await waitFor(() => expect(save()).toBeEnabled());
});

it("ignores an earlier response even when the transport ignores abort", async () => {
  const { request, onSave } = setup();
  await waitFor(() => expect(save()).toBeEnabled());
  let finish!: (response: Response) => void;
  request.mockReturnValueOnce(new Promise(resolve => { finish = resolve; }));
  await userEvent.selectOptions(frequency(), "daily");
  await waitFor(() => expect(request).toHaveBeenCalledTimes(2));
  request.mockResolvedValueOnce(preview("2027-01-04T00:00:00Z"));
  await userEvent.selectOptions(frequency(), "weekdays");
  expect(save()).toBeDisabled();
  await screen.findByText(/2027-01-04 09:00:00/);
  await act(async () => finish(preview("2027-01-01T00:00:00Z")));
  expect(screen.getByText("Weekdays 09:00")).toBeVisible();
  expect(screen.getByText(/2027-01-04 09:00:00/)).toBeVisible();
  await userEvent.click(save());
  expect(onSave.mock.calls[0][0]).toMatchObject({ repeat: true, cron_formula: "0 9 * * 1-5" });
});

it("checks the Agent offset again when an abbreviation crosses seasons", async () => {
  const { request, onSave } = setup();
  request.mockImplementation(async (_, options) => {
    const { started_at } = JSON.parse(String(options.body));
    const summer = started_at.includes("-07-");
    return Response.json({
      started_at, scheduled_at: started_at, time_zone: summer ? "EDT" : "EST",
      utc_offset_seconds: summer ? -14400 : -18000,
    });
  });
  await screen.findByText("Agent time zone · EST");
  fireEvent.change(screen.getByLabelText("Start time"), { target: { value: "2027-07-01T09:00" } });
  await screen.findByText("Agent time zone · EDT");
  await waitFor(() => expect(save()).toBeEnabled());
  await userEvent.click(save());
  expect(onSave.mock.calls[0][0].started_at).toBe("2027-07-01T13:00:00.000Z");
});
