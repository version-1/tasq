import type { Meta, StoryObj } from "@storybook/react-vite";
import { StoryLink } from "../stories/link";
import { Button } from "../button";
import { Header } from "./index";

const meta = {
  title: "UI/Shared/Header",
  component: Header,
  args: {
    Link: StoryLink,
    breadcrumb: "Home / Files",
    title: "Files",
    utilities: <input aria-label="Filter" type="search" />,
    create: { label: "New", onClick: () => undefined },
    viewsLabel: "Views",
    tabs: [{ label: "Recent", href: "#recent", active: true }, { label: "Saved", href: "#saved" }],
  },
} satisfies Meta<typeof Header>;

export default meta;

export const Default: StoryObj<typeof meta> = {};

export const WithAction: StoryObj<typeof meta> = {
  args: { trailingAction: <Button variant="secondary">Copy</Button> },
};
