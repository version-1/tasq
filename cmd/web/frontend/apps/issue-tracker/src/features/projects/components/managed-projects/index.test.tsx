import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { expect, it, vi } from "vitest";
import { projectFixtures } from "@/mocks/fixtures/projects";
import { ManagedProjects } from "./index";

it("lists archived and deleting projects but only links to available settings", () => {
  render(
    <MemoryRouter>
      <ManagedProjects
        projects={[
          projectFixtures[0],
          { ...projectFixtures[1], status: "archived", remote: "https://example.org/docs.git" },
          { ...projectFixtures[2], status: "deleting" },
        ]}
        refresh={vi.fn()}
        onAddProject={vi.fn()}
      />
    </MemoryRouter>,
  );
  expect(screen.getAllByRole("listitem")).toHaveLength(3);
  expect(screen.getAllByRole("link")).toHaveLength(1);
  expect(screen.getByRole("link", { name: "Settings for Tasq" })).toHaveAttribute("href", "/projects/tasq/settings");
  expect(screen.getByRole("button", { name: "Restore" })).toBeEnabled();
});

it("offers project creation when the list is empty", async () => {
  const onAddProject = vi.fn();
  render(<ManagedProjects projects={[]} refresh={vi.fn()} onAddProject={onAddProject} />);
  expect(screen.getByText("No projects yet.")).toBeVisible();
  await userEvent.click(screen.getByRole("button", { name: "Add project" }));
  expect(onAddProject).toHaveBeenCalledOnce();
});
