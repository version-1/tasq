import type { Meta, StoryObj } from "@storybook/react-vite";
import { StoryLink } from "../stories/link";
import { TasqLogo } from "../tasq-logo";
import { Sidebar } from "./index";

const meta = {
  title: "UI/Shared/Sidebar",
  component: Sidebar,
  args: {
    Link: StoryLink,
    brand: <TasqLogo />,
    home: { href: "#home", label: "Home" },
    navigationLabel: "Navigation",
    navigation: [{ label: "Home", href: "#home", active: true }],
    section: {
      title: "Folders",
      label: "Folders",
      addLabel: "New folder",
      onAdd: () => undefined,
      items: [{ label: "Files", href: "#files" }],
    },
    settings: { label: "Settings", href: "#settings" },
    serviceSwitch: {
      target: "Agent", service: "agent", path: "/",
      labels: { switchService: "Switch service", checking: "Checking…", unavailable: "Unavailable" },
    },
    themeLabel: "Dark mode",
    isDarkMode: false,
    onDarkModeChange: () => undefined,
    buildInfo: { version: "dev" },
  },
} satisfies Meta<typeof Sidebar>;

export default meta;

export const Default: StoryObj<typeof meta> = {};

export const ReadOnlyProjects: StoryObj<typeof meta> = {
  args: {
    section: { title: "Projects", label: "Projects", items: [{ label: "Tasq", href: "#tasq" }] },
  },
};
