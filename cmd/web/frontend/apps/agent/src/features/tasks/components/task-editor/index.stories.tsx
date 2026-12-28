import { BulkEditor } from "./BulkEditor";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { taskLabels } from "../../../../lib/taskLabels";
import { TaskEditor } from ".";

const meta = {
  title: "Features/Agent/TaskEditor",
  component: TaskEditor,
  args: {
    project: 1, text: taskLabels.en, locked: false,
    onSave: () => {}, onDelete: () => {},
  },
} satisfies Meta<typeof TaskEditor>;
export default meta;

export const New: StoryObj<typeof meta> = {};

export const Bulk = {
  render: () => <BulkEditor project={1} count={3} language="en" locked={false}
    cancel={() => {}} apply={() => {}} />,
};
