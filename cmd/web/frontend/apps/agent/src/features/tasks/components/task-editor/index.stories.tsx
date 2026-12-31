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

export const New: StoryObj<typeof meta> = {
  args: { destinations: [{ id: 1, label: "Alpha" }, { id: 2, label: "Beta" }] },
};

export const Bulk = {
  render: () => <BulkEditor project={1} count={3} language="en" locked={false}
    cancel={() => {}} apply={() => {}} />,
};

export const Weekdays: StoryObj<typeof meta> = {
  args: {
    text: taskLabels.ja,
    task: {
      id: 1, project_id: 1, agent_id: 3, name: "朝のレポート", instruction: "未完了の Issue をまとめてください。",
      session: { id: 4, thread_id: null }, enabled: true, state: "idle",
      started_at: "2026-12-01T00:00:00Z", scheduled_at: "2027-01-04T00:00:00Z",
      repeat: true, cron_formula: "0 9 * * 1-5",
    },
  },
};
