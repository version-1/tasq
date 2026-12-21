import type { Meta, StoryObj } from "@storybook/react-vite";
import { storyComments } from "@/stories/fixtures";
import { CommentContent } from "./index";

const meta = {
  title: "Features/Issues/CommentContent",
  component: CommentContent,
  args: { comment: storyComments[0], emptyText: "No body" },
} satisfies Meta<typeof CommentContent>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const WithDetails: Story = {
  args: { comment: { ...storyComments[0], details: "- Check CI\n- Retry deployment" } },
};
