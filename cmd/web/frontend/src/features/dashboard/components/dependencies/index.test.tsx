import { render, screen, fireEvent } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { storyIssue } from "@/stories/fixtures";
import "@/lib/i18n";
import { Dependencies } from "./index";

afterEach(() => {
  vi.unstubAllGlobals();
  localStorage.clear();
});

beforeEach(() => {
  vi.stubGlobal(
    "ResizeObserver",
    class {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  );
});

it("keeps cards visible while hover highlights a dependency path without remeasurement", () => {
  const issues = [1, 2, 3].map((id) => ({
    ...storyIssue(),
    id,
    status: "ready" as const,
    dependency_ids: id === 1 ? [] : [1],
  }));
  render(
    <MemoryRouter>
      <Dependencies issues={issues} onStatusChange={vi.fn()} onResolveIssue={vi.fn()} />
    </MemoryRouter>,
  );
  const card = screen.getByTestId("rf__node-2");
  const sibling = screen.getByTestId("rf__node-3");
  fireEvent.mouseEnter(card);
  expect(sibling).toHaveStyle({ opacity: "0.2" });
  expect(card).toBeVisible();
  fireEvent.mouseLeave(card);
  expect(sibling).toHaveStyle({ opacity: "1" });
  expect(card).toBeVisible();
});

it("shares visibility settings across modes and exposes only Board ready and resolve actions", () => {
  const issues = (["done", "blocked", "backlog", "done", "done", "review"] as const).map((status, index) => ({
    ...storyIssue(),
    id: index + 1,
    title: "Task " + (index + 1),
    status,
    dependency_ids: [[], [1], [1], [], [4], []][index],
  }));
  const onStatusChange = vi.fn(),
    onResolveIssue = vi.fn();
  const view = (
    <MemoryRouter>
      <Dependencies issues={issues} onStatusChange={onStatusChange} onResolveIssue={onResolveIssue} />
    </MemoryRouter>
  );
  const { unmount } = render(view);
  expect(screen.getByText("#1 Task 1")).toHaveAttribute("href", "/issues/1");
  expect(screen.queryByText("#4 Task 4")).toBeNull();
  expect(screen.queryByText("#6 Task 6")).toBeNull();
  const actions = document.querySelectorAll(".react-flow__node button");
  expect(actions).toHaveLength(2);
  actions.forEach((action) => fireEvent.click(action));
  expect(onStatusChange).toHaveBeenCalledWith(3, "ready");
  expect(onResolveIssue).toHaveBeenCalledWith(2);
  fireEvent.click(screen.getAllByRole("button", { pressed: false })[0]);
  expect(screen.getAllByRole("progressbar")).toHaveLength(1);
  for (const box of screen.getAllByRole("checkbox")) fireEvent.click(box);
  expect(screen.getAllByRole("progressbar")).toHaveLength(3);
  fireEvent.click(screen.getAllByRole("button", { expanded: true })[0]);
  expect(screen.queryByText("#2 Task 2")).toBeNull();
  unmount();
  render(view);
  expect(screen.getAllByRole("progressbar")).toHaveLength(3);
  fireEvent.click(screen.getAllByRole("button", { pressed: false })[0]);
  expect(screen.getByText("#6 Task 6")).toBeInTheDocument();
});
