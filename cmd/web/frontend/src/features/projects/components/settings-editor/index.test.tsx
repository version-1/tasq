import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, vi } from "vitest";
import { SettingsEditor } from "./index";

afterEach(() => vi.unstubAllGlobals());

it("clears only the selected override, preserves empty hooks and shows inherited values", async () => {
  const effective = { model: "local", after_run: "test", retention_days: 7 };
  const fetch = vi.fn()
    .mockResolvedValueOnce(Response.json({ data: { overrides: { model: "local" }, effective } }))
    .mockResolvedValueOnce(Response.json({ data: { overrides: { after_run: "" }, effective: { ...effective, model: "global", after_run: "" } } }));
  vi.stubGlobal("fetch", fetch);
  render(<SettingsEditor projectID={4} />);
  expect(await screen.findByLabelText("Model")).toHaveValue("local");
  expect(screen.queryByLabelText("Retention days")).toBeNull();
  await userEvent.click(screen.getByLabelText("Clear override Model"));
  await userEvent.type(screen.getByLabelText("After run"), "x{backspace}");
  await userEvent.click(screen.getByText("Save"));
  expect(await screen.findByText(/Inherited.*global/)).toBeVisible();
  expect(fetch.mock.calls[1][0]).toBe("/tracker/api/v1/projects/4/settings");
  expect(JSON.parse(fetch.mock.calls[1][1].body)).toEqual({ model: null, after_run: "" });
});

it("saves numeric global overrides including zero", async () => {
  const data = { overrides: {}, effective: { retention_days: 7 } };
  const fetch = vi.fn().mockImplementation(() => Promise.resolve(Response.json({ data })));
  vi.stubGlobal("fetch", fetch);
  render(<SettingsEditor />);
  await userEvent.type(await screen.findByLabelText("Retention days"), "0");
  await userEvent.click(screen.getByText("Save"));
  expect(await screen.findByText("Saved")).toBeVisible();
  expect(JSON.parse(fetch.mock.calls[1][1].body)).toEqual({ retention_days: 0 });
});
