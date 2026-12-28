import type { Meta, StoryObj } from "@storybook/react-vite";
import { StoryLink } from "../stories/link";
import { Sidebar } from "./index";

const meta = {
  title: "UI/Shared/Sidebar",
  component: Sidebar,
  args: {
    Link: StoryLink,
    brand: "tasq",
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
      current: "Issue Tracker", target: "Agent", service: "agent", path: "/",
      labels: { switchService: "Switch service", checking: "Checking…", unavailable: "Unavailable", retry: "Retry" },
    },
    themeLabel: "Dark mode",
    isDarkMode: false,
    onDarkModeChange: () => undefined,
    buildInfo: { version: "dev" },
  },
} satisfies Meta<typeof Sidebar>;

export default meta;

export const Default: StoryObj<typeof meta> = {};
