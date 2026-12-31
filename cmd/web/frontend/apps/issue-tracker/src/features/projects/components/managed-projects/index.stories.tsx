import type { Meta, StoryObj } from "@storybook/react-vite";
import { projectFixtures } from "@/mocks/fixtures/projects";
import { ManagedProjects } from "./index";

const meta = {
  title: "Features/Projects/ManagedProjects",
  component: ManagedProjects,
  args: {
    onAddProject: () => undefined,
    refresh: async () => {},
    projects: projectFixtures,
  },
} satisfies Meta<typeof ManagedProjects>;

export default meta;
export const Default: StoryObj<typeof meta> = {};
export const Empty: StoryObj<typeof meta> = { args: { projects: [] } };
export const Mixed: StoryObj<typeof meta> = {
  args: {
    projects: [
      projectFixtures[0],
      { ...projectFixtures[1], remote: "https://example.org/docs.git", status: "failed", failureReason: "Clone failed" },
      { ...projectFixtures[2], remote: "https://example.org/sample.git", status: "archived" },
    ],
  },
};
