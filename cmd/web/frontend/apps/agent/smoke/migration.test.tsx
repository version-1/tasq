import "@testing-library/jest-dom/vitest";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { afterEach, expect, it, vi } from "vitest";
import { App } from "../src/App";
import type { Project } from "../src/lib/generated/agent";

// scripts/agent-smoke.py supplies a disposable Agent with two projects.
const origin = process.env.TASQ_SMOKE_AGENT;
const task = process.env.TASQ_SMOKE_TASK;

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

it.skipIf(!origin || !task)("opens existing data, copies and retries only rejected destinations", async () => {
  expect(origin).toMatch(/^http:\/\/127\.0\.0\.1:\d+$/);
  const request = globalThis.fetch;
  const projects: Project[] = await (await request(origin + "/api/v1/projects")).json();
  const alpha = projects.find(project => project.key === "alpha")!;
  const beta = projects.find(project => project.key === "beta")!;
  const posts: string[] = [];
  const collection = (project: Project) => `/api/v1/projects/${project.id}/tasks`;
  vi.stubGlobal("fetch", (path: string, options: RequestInit) => {
    if (options.method === "POST" && path.endsWith("/tasks")) {
      posts.push(path);
      // Force one definite rejection. All successful writes use the live service.
      if (path === collection(beta) && posts.filter(item => item === path).length === 1) {
        return Response.json({}, { status: 400 });
      }
    }
    return request(origin + path, options);
  });
  vi.stubGlobal("matchMedia", () => ({
    matches: false, addEventListener: vi.fn(), removeEventListener: vi.fn(),
  }));
  const open = (id: string) => render(
    <MemoryRouter initialEntries={[`/projects/${alpha.id}/tasks/${id}`]}><App /></MemoryRouter>,
  );
  const button = (name: string) => screen.getByRole("button", { name });
  open(task!);
  expect(await screen.findByLabelText("Instructions")).toHaveValue("updated");
  await userEvent.click(screen.getByRole("link", { name: "Run history" }));
  await screen.findByText(new RegExp("^#" + process.env.TASQ_SMOKE_RUN + "\\b"));
  await userEvent.click(screen.getByRole("link", { name: "Settings" }));
  await userEvent.type(await screen.findByLabelText("Instructions"), " from UI");
  await waitFor(() => expect(button("Save")).toBeEnabled());
  await userEvent.click(button("Save"));
  await screen.findByText("Saved.");
  await userEvent.click(button("Copy task"));
  await userEvent.click(await screen.findByLabelText(beta.name));
  await waitFor(() => expect(button("Copy task")).toBeEnabled());
  await userEvent.click(button("Copy task"));
  await userEvent.click(await screen.findByRole("button", { name: "Retry failed destinations (1)" }));
  await screen.findByText(new RegExp(beta.name + ".*#"));
  expect(posts).toEqual([collection(alpha), collection(beta), collection(beta)]);

  cleanup();
  open("new");
  await userEvent.type(await screen.findByLabelText("Name"), "Multiple");
  await userEvent.type(screen.getByLabelText("Instructions"), "Fresh");
  await userEvent.click(screen.getByLabelText(beta.name));
  await waitFor(() => expect(button("Save")).toBeEnabled());
  await userEvent.click(button("Save"));
  await screen.findByText(new RegExp(beta.name + ".*#"));
  expect(posts.slice(3)).toEqual([collection(alpha), collection(beta)]);
});
