import type { Meta, StoryObj } from "@storybook/react-vite";
import { storyIssue } from "@/stories/fixtures";
import { Dependencies } from "./index";

const meta = {
  title: "Features/Dashboard/Dependencies",
  component: Dependencies,
  args: {
    issues: (
      [
        [1, "Design", "done", []],
        [2, "API", "blocked", [1]],
        [3, "UI", "in_progress", [1]],
        [4, "Integration", "backlog", [2, 3]],
        [5, "Release", "done", []],
        [6, "Publish", "done", [5]],
        [7, "Research", "ready", []],
      ] as const
    ).map(([id, title, status, parents]) => ({
      ...storyIssue(),
      id,
      title,
      status,
      dependency_ids: [...parents],
    })),
    onStatusChange: async () => {},
    onResolveIssue: () => {},
  },
} satisfies Meta<typeof Dependencies>;
export default meta;
export const Default: StoryObj<typeof meta> = {};
export const Project: StoryObj<typeof meta> = { args: { showProjectFilter: false } };
