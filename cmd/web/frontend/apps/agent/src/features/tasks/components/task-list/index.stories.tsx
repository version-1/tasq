import type { Meta, StoryObj } from "@storybook/react-vite";
import { TaskList } from ".";

const meta = {
  title: "Features/Agent/TaskList",
  component: TaskList,
  args: {
    operations: { pending: false, results: [], submit: async () => {}, retryFailed: async () => {} },
    language: "en", scroll: { current: null }, tasks: [] },
} satisfies Meta<typeof TaskList>;
export default meta;

export const Empty: StoryObj<typeof meta> = {};
export const Running: StoryObj<typeof meta> = {
  args: { tasks: [{
    id: 7, name: "Weekly report", project: { id: 1, key: "ops", name: "Operations" },
    enabled: true, repeat: true, cron_formula: "0 9 * * 1", state: "running", active_run_id: 12,
    started_at: "2026-12-01T09:00:00Z", scheduled_at: "2027-01-04T09:00:00Z",
    latest_result: { id: 11, status: "succeeded", finished_at: "2026-12-21T09:10:00Z" },
  }] },
};

export const PartialFailure: StoryObj<typeof meta> = {
  args: {
    ...Running.args,
    operations: {
      ...meta.args.operations,
      results: [
        { key: "1/6", label: "ops / Daily report #6", action: "disable", run: async () => {} },
        { key: "1/7", label: "ops / Weekly report #7", action: "disable", run: async () => {}, error: "conflict" },
      ],
    },
  },
};
