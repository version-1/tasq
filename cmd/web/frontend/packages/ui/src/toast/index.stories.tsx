import type { Meta, StoryObj } from "@storybook/react-vite";
import { ToastStack } from "./index";

const meta = {
  title: "UI/Shared/ToastStack",
  component: ToastStack,
  args: {
    labels: { region: "Messages", dismiss: "Dismiss", error: "Error", success: "Success" },
    toasts: [{ id: "1", message: "Saved", type: "success" }],
    onDismiss: () => undefined,
  },
} satisfies Meta<typeof ToastStack>;

export default meta;

export const Default: StoryObj<typeof meta> = {};
