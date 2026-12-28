import type { Meta, StoryObj } from "@storybook/react-vite";
import { taskLabels } from "../../../../lib/taskLabels";
import { TaskRuns } from ".";

const meta = {
  title: "Features/Agent/TaskRuns",
  component: TaskRuns,
  args: {
    text: taskLabels.en, locked: false,
    loading: false, failed: false, resetDone: false, runs: [],
    onAction: () => {}, refresh: () => {},
    task: {
      id: 7, project_id: 1, agent_id: 2, name: "Review", instruction: "Review changes",
      enabled: true, repeat: false, state: "idle", session: { id: 1, thread_id: null },
      started_at: "2026-12-01T09:00:00Z", scheduled_at: null,
    },
  },
} satisfies Meta<typeof TaskRuns>;
export default meta;

export const Empty: StoryObj<typeof meta> = {};
export const Error: StoryObj<typeof meta> = { args: { failed: true, runs: undefined } };
