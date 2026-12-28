import "@testing-library/jest-dom/vitest";
import { cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { App } from "./App";

beforeEach(() => {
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
