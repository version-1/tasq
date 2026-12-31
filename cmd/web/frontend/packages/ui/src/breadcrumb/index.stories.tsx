import type { Meta, StoryObj } from "@storybook/react-vite";
import { StoryLink } from "../stories/link";
import { Breadcrumb } from "./index";

const meta = {
  title: "UI/Shared/Breadcrumb",
  component: Breadcrumb,
  args: {
    Link: StoryLink,
    label: "Breadcrumb",
    items: [{ label: "Home", href: "#home" }, { label: "Files" }],
  },
} satisfies Meta<typeof Breadcrumb>;

export default meta;

export const Default: StoryObj<typeof meta> = {};
