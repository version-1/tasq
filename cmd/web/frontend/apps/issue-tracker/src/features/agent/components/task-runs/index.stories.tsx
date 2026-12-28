import type { Meta, StoryObj } from "@storybook/react-vite";
import { appQueryClient } from "@/lib/query-client";
import type { AgentRun, AgentTask } from "@/lib/types";
import { TaskRuns } from "./index";

const time = "2026-12-01T00:00:00Z";
const task: AgentTask = {
  id: 7, project_id: 1, agent_id: 1, session: { id: 1, thread_id: null },
  name: "Report", instruction: "Summarize open issues", repeat: false,
  enabled: true, started_at: time, scheduled_at: null, state: "completed",
};
const runs: AgentRun[] = [
  { id: 2, task_id: 7, trigger: "scheduled", status: "skipped", reason: "busy",
    created_at: time, finished_at: time },
  { id: 1, task_id: 7, trigger: "manual", status: "succeeded", instruction: "List issues",
    created_at: time, started_at: time, finished_at: time, final_answer: "Three open issues." },
];

const meta = {
  title: "Features/Agent/TaskRuns",
  component: TaskRuns,
  args: { task, stale: false },
  beforeEach: () => {
    const queryKey = ["agentTasks", 1, "7", "runs"];
    appQueryClient.setQueryData(queryKey, runs);
    return () => appQueryClient.removeQueries({ queryKey });
  },
} satisfies Meta<typeof TaskRuns>;

export default meta;
type Story = StoryObj<typeof meta>;
export const History: Story = {};
export const Unavailable: Story = { args: { stale: true } };
