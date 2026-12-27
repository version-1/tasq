import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it, vi } from "vitest";
import "@/lib/i18n";
import { AutoMergeControl } from "./index";

it("starts immediately, cancels from either surface and stops only while running", async () => {
  const user = userEvent.setup();
  const change = vi.fn();
  const view = (state: "idle" | "pending" | "running" | "stopping" | "unverified") => {
    const props = { change, id: 42, disabled: false, state, url: "https://example.com/pull/42" };
    return <><AutoMergeControl {...props} menu /><AutoMergeControl {...props} /></>;
  };
  const { rerender } = render(view("idle"));
  const toggle = () => screen.getByRole("menuitemcheckbox");
  expect(toggle()).toHaveAttribute("aria-checked", "false");
  await user.click(toggle());
  rerender(view("pending"));
  expect(toggle()).toHaveAttribute("aria-checked", "true");
  expect(screen.getByText("Auto Merge Pending")).toBeInTheDocument();
  await user.click(toggle());
  await user.click(screen.getByRole("button", { name: "Cancel" }));
  rerender(view("running"));
  expect(screen.queryByRole("menuitemcheckbox")).toBeNull();
  expect(screen.getByText("Auto Merging")).toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Stop" }));
  rerender(view("stopping"));
  expect(screen.getByText("Stopping")).toBeInTheDocument();
  expect(screen.queryByRole("button")).toBeNull();
  expect(screen.queryByRole("menuitemcheckbox")).toBeNull();
  rerender(view("unverified"));
  expect(screen.getByRole("link")).toHaveAttribute("href", "https://example.com/pull/42");
  await user.click(toggle());
  expect(change.mock.calls).toEqual([["start"], ["stop"], ["stop"], ["stop"], ["start"]]);
});

it.each(["invalid", "busy", "no_session", "offline"] as const)("explains %s without allowing activation", async state => {
  const user = userEvent.setup();
  const change = vi.fn();
  render(<AutoMergeControl menu id={42} state={state} disabled={false} change={change} />);
  const toggle = screen.getByRole("menuitemcheckbox");
  expect(toggle).toHaveAttribute("aria-disabled", "true");
  expect(screen.queryByRole("tooltip")).toBeNull();
  await user.hover(toggle);
  const tooltip = screen.getByRole("tooltip");
  expect(tooltip).toBeVisible();
  if (state === "busy") expect(tooltip).toHaveTextContent("Agent busy");
  await user.unhover(toggle);
  expect(tooltip).not.toBeVisible();
  await user.tab();
  expect(toggle).toHaveFocus();
  expect(tooltip).toBeVisible();
  expect(toggle).toHaveAccessibleDescription(tooltip.textContent!);
  await user.keyboard("{Escape}");
  expect(tooltip).not.toBeVisible();
  await user.keyboard("{Enter}");
  await user.click(toggle);
  expect(change).not.toHaveBeenCalled();
});
