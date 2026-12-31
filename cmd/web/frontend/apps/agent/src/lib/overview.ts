import { listAllTasks, listProjects } from "./generated/agent";

export async function loadOverview(signal: AbortSignal) {
  const [projects, tasks] = await Promise.all([listProjects({ signal }), listAllTasks({ signal })]);
  if (projects.status !== 200 || tasks.status !== 200 ||
      !Array.isArray(projects.data) || !Array.isArray(tasks.data)) {
    throw new Error("Unable to load Agent tasks");
  }
  return { projects: projects.data, tasks: tasks.data };
}
