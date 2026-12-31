import type { Meta, StoryObj } from "@storybook/react-vite";
import { Table } from "./index";

const meta = {
  title: "UI/Shared/Table",
  component: Table,
  args: {
    children: <tbody><tr><td>Example</td></tr></tbody>,
  },
} satisfies Meta<typeof Table>;

export default meta;

export const Default: StoryObj<typeof meta> = {};
