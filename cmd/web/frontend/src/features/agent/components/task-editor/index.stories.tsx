import type { Meta, StoryObj } from "@storybook/react-vite";
import { TaskEditor } from "./index";

const meta = {
  title: "Features/Agent/TaskEditor",
  component: TaskEditor,
  args: { projectID: 1, base: "/projects/tasq/tasks" },
} satisfies Meta<typeof TaskEditor>;

export default meta;
type Story = StoryObj<typeof meta>;
export const Default: Story = {};
export const Completed: Story = {
  args: {
    task: {
      id: 1, project_id: 1, agent_id: 1, session: { id: 1, thread_id: null },
      name: "Report", instruction: "Summarize open issues", repeat: false,
      enabled: true, started_at: "2026-12-01T00:00:00Z", scheduled_at: null, state: "completed",
    },
  },
};
