import type { Meta, StoryObj } from "@storybook/react-vite";
import { storyComments } from "@/stories/fixtures";
import { CommentCard } from "./index";

const meta = {
  title: "Features/Issues/IssueDetail/CommentCard",
  component: CommentCard,
  args: {
    comment: storyComments[0],
  },
} satisfies Meta<typeof CommentCard>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Default: Story = {};

export const WithContinueAction: Story = {
  args: {
    comment: {
      ...storyComments[0],
      type: "blocker",
    },
    onContinueWithComment: async () => undefined,
  },
};

export const WithDetails: Story = {
  args: {
    comment: {
      ...storyComments[0],
      details: ["- Check CI permissions", "- Retry deployment", "", "```", "error ".repeat(100), "```"].join("\n"),
    },
  },
};
