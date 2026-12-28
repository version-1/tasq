import type { Meta, StoryObj } from "@storybook/react-vite";
import { TaskView } from "./index";

const meta = {
  title: "Features/Agent/TaskView",
  component: TaskView,
  args: { projectID: 1, base: "/projects/tasq/tasks" },
} satisfies Meta<typeof TaskView>;

export default meta;
type Story = StoryObj<typeof meta>;
export const Default: Story = {};
