import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, vi } from "vitest";
import { projectFixtures } from "@/mocks/fixtures/projects";
import { AddProjectDialog } from "./index";

afterEach(() => vi.unstubAllGlobals());

it("warns about archived duplicates and registers another slug", async () => {
  const user = userEvent.setup();
  const fetch = vi.fn().mockResolvedValue(Response.json({ data: { status: "pending" } }, { status: 201 }));
  vi.stubGlobal("fetch", fetch);
  const close = vi.fn();
  render(<AddProjectDialog onCancel={close} projects={[
    { ...projectFixtures[0], status: "archived", remote: "git@example.org:org/demo.git" },
  ]} />);
  await user.type(screen.getByLabelText(/Git URL/), "https://example.org/org/demo.git");
  expect(screen.getByRole("alert")).toHaveTextContent(/already registered/);
  expect(screen.getByLabelText("Key")).toHaveValue("demo");
  await user.type(screen.getByLabelText("Key"), "-2");
  await user.click(screen.getByRole("button", { name: "Add" }));
  await waitFor(() => expect(close).toHaveBeenCalled());
  expect(JSON.parse(fetch.mock.calls[0][1].body)).toMatchObject({
    key: "demo-2", name: "demo-2", remote: "https://example.org/org/demo.git",
  });
});
