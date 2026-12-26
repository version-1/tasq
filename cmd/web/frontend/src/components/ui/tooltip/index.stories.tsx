import type { Meta, StoryObj } from "@storybook/react-vite";
import { Tooltip } from "./index";

const meta = {
  title: "UI/Tooltip",
  component: Tooltip,
  parameters: { layout: "centered" },
  args: {
    content: "Select an item first",
    children: (id, anchor) => anchor(<button aria-describedby={id} aria-disabled="true">Export</button>),
  },
} satisfies Meta<typeof Tooltip>;

export default meta;
export const Default: StoryObj<typeof meta> = {};
