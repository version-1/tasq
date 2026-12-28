import {
  cancelRun, createTask, deleteTask, getTask, listRuns, replaceTask, resetSession, runTask,
  type ReplaceTask, type Task,
} from "./generated/agent";

export type { ReplaceTask, Task, Run } from "./generated/agent";

export class TaskError extends Error {
  constructor(readonly status: number) {
    super("Agent request failed");
  }
}

function owned(task: Task, project: number, id?: number) {
  if (task.project_id !== project || (id !== undefined && task.id !== id) ||
      !Number.isSafeInteger(task.id) || task.id <= 0) {
    // A malformed create response may still represent a committed write.
    if (id === undefined) throw new Error("Unexpected created task identity");
    throw new TaskError(404);
  }
  return task;
}

export async function loadTask(project: number, id: number, signal?: AbortSignal) {
  const result = await getTask(project, id, { signal });
  if (result.status !== 200) throw new TaskError(result.status);
  return owned(result.data, project, id);
}

export async function saveTask(project: number, id: number | undefined, fields: ReplaceTask) {
  const result = id === undefined ? await createTask(project, fields) : await replaceTask(project, id, fields);
  if (result.status !== 200 && result.status !== 201) throw new TaskError(result.status);
  return owned(result.data, project, id);
}

export async function removeTask(project: number, id: number) {
  const result = await deleteTask(project, id);
  if (result.status !== 204) throw new TaskError(result.status);
}

export async function loadRuns(project: number, task: number, signal: AbortSignal) {
  const result = await listRuns(project, task, { signal });
  if (result.status !== 200) throw new TaskError(result.status);
  if (!result.data.every(run => run.task_id === task)) throw new TaskError(404);
  return result.data;
}

export type RunAction = "run" | "reset" | { cancel: number };

export async function performRunAction(project: number, task: number, action: RunAction) {
  const result = action === "run" ? await runTask(project, task)
    : action === "reset" ? await resetSession(project, task)
    : await cancelRun(project, task, action.cancel);
  if (result.status !== 200 && result.status !== 202) throw new TaskError(result.status);
}

export type TaskChanges = Partial<Pick<ReplaceTask, "name" | "instruction" | "enabled">> & {
  schedule?: Pick<ReplaceTask, "started_at" | "repeat" | "cron_formula">;
};

export async function updateTask(project: number, id: number, changes: TaskChanges) {
  const current = await loadTask(project, id);
  const { name, instruction, enabled, started_at, repeat, cron_formula } = current;
  if (changes.enabled === enabled && changes.name === undefined &&
      changes.instruction === undefined && !changes.schedule) return;
  const saved = await saveTask(project, id, {
    name: changes.name ?? name,
    instruction: changes.instruction ?? instruction,
    enabled: changes.enabled ?? enabled,
    ...(changes.schedule ?? { started_at, repeat, cron_formula }),
  });
  if (changes.enabled !== undefined && saved.enabled !== changes.enabled) throw new TaskError(409);
}
