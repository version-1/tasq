import { createTask, deleteTask, getTask, listTasks, replaceTask, type ReplaceTask } from "./generated/agent";

export class TaskError extends Error {
  constructor(readonly status: number) {
    super("Agent request failed");
  }
}

export async function loadTasks(project: number, signal: AbortSignal) {
  const result = await listTasks(project, { signal });
  if (result.status !== 200) throw new TaskError(result.status);
  return result.data;
}

export async function loadTask(project: number, id: number, signal: AbortSignal) {
  const result = await getTask(project, id, { signal });
  if (result.status !== 200) throw new TaskError(result.status);
  return result.data;
}

export async function saveTask(project: number, id: number | undefined, fields: ReplaceTask) {
  const result = id === undefined ? await createTask(project, fields) : await replaceTask(project, id, fields);
  if (result.status !== 200 && result.status !== 201) throw new TaskError(result.status);
  return result.data;
}

export async function removeTask(project: number, id: number) {
  const result = await deleteTask(project, id);
  if (result.status !== 204) throw new TaskError(result.status);
}
