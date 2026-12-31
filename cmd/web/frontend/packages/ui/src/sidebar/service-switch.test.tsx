import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ServiceSwitch } from "./service-switch";

const origin = "http://127.0.0.1:43567";
const props = {
  target: "Agent", service: "agent", path: "/?project=9",
  labels: { switchService: "Switch", checking: "Checking", unavailable: "Offline" },
};
const assign = vi.fn();

beforeEach(() => {
  assign.mockClear();
  vi.stubGlobal("location", { assign });
});

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

it.each([
  props,
  { ...props, target: "Issue Tracker", service: "issue-tracker", path: "/projects/demo/issues" },
])("opens $target with one click after checking its identity", async (destination) => {
  const fetch = vi.fn()
    .mockResolvedValueOnce(new Response(origin))
    .mockResolvedValueOnce(new Response(destination.service));
  vi.stubGlobal("fetch", fetch);
  const user = userEvent.setup();
  render(<ServiceSwitch {...destination} />);
  await user.click(screen.getByRole("button", { name: "Switch: " + destination.target }));
  expect(fetch).toHaveBeenCalledTimes(2);
  expect(fetch).toHaveBeenLastCalledWith(origin + "/ui/health", expect.objectContaining({
    cache: "no-store", credentials: "omit", redirect: "error",
  }));
  expect(assign).toHaveBeenCalledExactlyOnceWith(origin + destination.path);
});

it("stays on the page for an unexpected service and retries with Enter", async () => {
  const fetch = vi.fn()
    .mockResolvedValueOnce(new Response(origin))
    .mockResolvedValueOnce(new Response("<html>"))
    .mockResolvedValueOnce(new Response(origin))
    .mockResolvedValueOnce(new Response("agent"));
  vi.stubGlobal("fetch", fetch);
  const user = userEvent.setup();
  render(<ServiceSwitch {...props} />);
  await user.tab();
  await user.keyboard("{Enter}");
  expect(screen.getByText("Offline")).toBeVisible();
  expect(assign).not.toHaveBeenCalled();
  expect(screen.getByRole("button")).toHaveFocus();
  await user.keyboard("{Enter}");
  expect(assign).toHaveBeenCalledExactlyOnceWith(origin + props.path);
});

it("times out and ignores late success", async () => {
  vi.useFakeTimers();
  const late = Promise.withResolvers<Response>();
  vi.stubGlobal("fetch", vi.fn().mockResolvedValueOnce(new Response(origin)).mockReturnValue(late.promise));
  render(<ServiceSwitch {...props} />);
  await act(async () => screen.getByRole("button").click());
  expect(screen.getByRole("button")).toHaveAttribute("aria-disabled", "true");
  await act(async () => { await vi.advanceTimersByTimeAsync(2500); });
  await act(async () => late.resolve(new Response("agent")));
  expect(assign).not.toHaveBeenCalled();
  expect(screen.getByText("Offline")).toBeVisible();
});

it("keeps an unresolved project from falling back to the global page", async () => {
  const fetch = vi.fn();
  vi.stubGlobal("fetch", fetch);
  const user = userEvent.setup();
  render(<ServiceSwitch {...props} path={null} />);
  const target = screen.getByRole("button", { name: "Switch: Agent" });
  expect(target).toHaveAttribute("aria-disabled", "true");
  await user.click(target);
  expect(fetch).not.toHaveBeenCalled();
});
