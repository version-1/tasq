import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { afterEach, expect, it, vi } from "vitest";
import { TabsProvider } from "@/context/tabs";
import { projectFixtures } from "@/mocks/fixtures/projects";
import SettingsPage from "./page";

vi.mock("@/components/layout", () => ({
  useLayoutShellData: () => ({
    loadState: { kind: "ready", projects: projectFixtures },
    refreshProjects: vi.fn(),
    onAddProject: vi.fn(),
  }),
  useLayoutData: () => ({
    summary: { generatedAt: "" },
    refreshIntervalMs: 3000,
    notifications: { state: "on", change: vi.fn() },
    language: "en",
    onRefreshIntervalChange: vi.fn(),
    onLanguageChange: vi.fn(),
  }),
}));

afterEach(() => vi.unstubAllGlobals());

it("keeps unsaved overrides while switching between settings and projects", async () => {
  const user = userEvent.setup();
  const data = { overrides: {}, effective: { model: "" } };
  vi.stubGlobal("fetch", vi.fn().mockResolvedValue(Response.json({ data })));
  const page = (key: string) => (
    <MemoryRouter>
      <TabsProvider activeKey={key}>
        <SettingsPage />
      </TabsProvider>
    </MemoryRouter>
  );
  const { rerender } = render(page("global"));
  await user.type(await screen.findByRole("textbox", { name: "Model" }), "draft");
  expect(screen.queryByRole("list")).not.toBeInTheDocument();

  rerender(page("projects"));
  expect(screen.getByRole("list")).toBeVisible();
  expect(screen.queryByRole("checkbox", { name: "Desktop notifications" })).not.toBeInTheDocument();
  expect(screen.queryByRole("textbox", { name: "Model" })).not.toBeInTheDocument();

  rerender(page("global"));
  expect(screen.getByRole("textbox", { name: "Model" })).toHaveValue("draft");
  expect(screen.getByRole("checkbox", { name: "Desktop notifications" })).toBeChecked();
  expect(screen.getByRole("button", { name: "Save" })).toBeEnabled();
});
