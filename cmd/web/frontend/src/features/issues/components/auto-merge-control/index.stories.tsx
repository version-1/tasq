import type { Meta, StoryObj } from "@storybook/react-vite";
import { AutoMergeControl } from "./index";

const meta = {
  title: "Features/Issues/AutoMergeControl",
  component: AutoMergeControl,
  args: { id: 42, disabled: false, change: () => {}, state: "idle" },
} satisfies Meta<typeof AutoMergeControl>;
export default meta;
type Story = StoryObj<typeof meta>;
export const Idle: Story = {};
export const Pending: Story = { args: { state: "pending" } };
export const Running: Story = { args: { state: "running" } };
export const Stopping: Story = { args: { state: "stopping" } };
export const Unverified: Story = { args: { state: "unverified" } };
