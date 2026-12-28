import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, vi } from "vitest";
import { ServiceSwitch } from "./service-switch";

const origin = "http://127.0.0.1:43567";
const props = {
  current: "Issue Tracker", target: "Agent", service: "agent", path: "/?project=9",
  labels: { switchService: "Switch", checking: "Checking", unavailable: "Offline", retry: "Retry" },
};

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

it("rechecks before navigating and stays on the page if the service stopped", async () => {
  const fetch = vi.fn()
    .mockResolvedValueOnce(new Response(origin))
    .mockResolvedValueOnce(new Response("agent"))
    .mockResolvedValueOnce(new Response(origin))
    .mockRejectedValueOnce(new Error("stopped"));
  vi.stubGlobal("fetch", fetch);
  const user = userEvent.setup();
  render(<ServiceSwitch {...props} />);
  await user.tab();
  await user.keyboard("{Enter}");
  expect(fetch).toHaveBeenLastCalledWith(origin + "/ui/health", expect.objectContaining({
    cache: "no-store", credentials: "omit", redirect: "error",
  }));
  await user.tab();
  await user.keyboard("{Enter}");
  expect(await screen.findByText("Offline")).toBeVisible();
  await user.keyboard("{Escape}");
  expect(screen.getByRole("button", { name: /Switch/ })).toHaveFocus();
});

it("disables an unexpected service and recovers on retry", async () => {
  const fetch = vi.fn()
    .mockResolvedValueOnce(new Response(origin))
    .mockResolvedValueOnce(new Response("<html>"))
    .mockResolvedValueOnce(new Response(origin))
    .mockResolvedValueOnce(new Response("agent"));
  vi.stubGlobal("fetch", fetch);
  const user = userEvent.setup();
  render(<ServiceSwitch {...props} />);
  await user.click(screen.getByRole("button", { name: /Switch/ }));
  const target = screen.getByRole("button", { name: "Agent" });
  expect(target).toHaveAttribute("aria-disabled", "true");
  await user.click(target);
  expect(fetch).toHaveBeenCalledTimes(2);
  await user.click(screen.getByText("Retry"));
  expect(target).toHaveAttribute("aria-disabled", "false");
});

it("times out and ignores late success", async () => {
  vi.useFakeTimers();
  const late = Promise.withResolvers<Response>();
  vi.stubGlobal("fetch", vi.fn().mockResolvedValueOnce(new Response(origin)).mockReturnValue(late.promise));
  render(<ServiceSwitch {...props} />);
  await act(async () => screen.getByRole("button").click());
  await act(async () => { await vi.advanceTimersByTimeAsync(2500); });
  await act(async () => late.resolve(new Response("agent")));
  expect(screen.getByText("Offline")).toBeVisible();
});

it("keeps an unresolved project from falling back to the global page", async () => {
  const fetch = vi.fn();
  vi.stubGlobal("fetch", fetch);
  const user = userEvent.setup();
  render(<ServiceSwitch {...props} path={null} />);
  await user.click(screen.getByRole("button", { name: /Switch/ }));
  const target = screen.getByRole("button", { name: "Agent" });
  expect(target).toHaveAttribute("aria-disabled", "true");
  await user.click(target);
  expect(fetch).not.toHaveBeenCalled();
});
