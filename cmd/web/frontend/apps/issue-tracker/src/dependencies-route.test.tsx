import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import { setupServer } from "msw/node";
import { MemoryRouter } from "react-router-dom";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";
import { App } from "./App";
import { i18n } from "@/lib/i18n";
import { handlers } from "@/mocks/handlers";

vi.mock("@tasq/ui/use-theme", () => ({ useTheme: () => ({ isDark: false, setIsDark: vi.fn() }) }));
vi.mock("@/features/dashboard/components/dependencies/Canvas", () => ({
  Canvas: ({ tasks }: { tasks: { projectKey: string }[] }) => (
    <output>{[...new Set(tasks.map((issue) => issue.projectKey))].sort().join(",")}</output>
  ),
}));

const server = setupServer(...handlers);
beforeAll(() => server.listen({ onUnhandledRequest: "error" }));
afterAll(() => server.close());
afterEach(() => localStorage.removeItem("tasq.dashboard.dependencies"));

describe("dependency routes", () => {
  it.each([
    ["/projects/tasq/dependencies", "tasq"],
    ["/projects/tasq/Dependencies", "tasq"],
    ["/projects/agent-docs/dependencies", "agent-docs"],
    ["/dashboard/dependencies", "agent-docs,some-project,tasq"],
  ])("passes the scoped issues to %s", async (path, projects) => {
    localStorage.setItem("tasq.dashboard.dependencies", JSON.stringify({ independent: true, completed: true }));
    render(
      <QueryClientProvider client={new QueryClient()}>
        <MemoryRouter initialEntries={[path]}><App /></MemoryRouter>
      </QueryClientProvider>,
    );

    expect(await screen.findByText(projects, { selector: "output" })).toBeInTheDocument();
    expect(Boolean(screen.queryByRole("combobox", { name: i18n.t("graph.projects") }))).toBe(path.startsWith("/dashboard/"));
    expect(document.querySelector(`a[href="${path.toLowerCase()}"]`)).toBeInTheDocument();
  });
});
