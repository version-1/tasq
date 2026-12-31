import type { Meta, StoryObj } from "@storybook/react-vite";
import { TasqLogo } from "./index";

const meta = {
  title: "UI/TasqLogo",
  component: TasqLogo,
} satisfies Meta<typeof TasqLogo>;

export default meta;

export const Default: StoryObj<typeof meta> = {};
