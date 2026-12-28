import type { Meta, StoryObj } from "@storybook/react-vite";
import { Breadcrumb } from "./index";

const meta = {
  title: "Layout/Breadcrumb",
  component: Breadcrumb,
  args: {
    segments: [{ label: "Dashboard", href: "/dashboard" }, { label: "#4" }],
  },
} satisfies Meta<typeof Breadcrumb>;

export default meta;

type Story = StoryObj<typeof meta>;

export const IssueDetail: Story = {};
