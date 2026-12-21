import { http, HttpResponse } from "msw";
import type { AgentTask, ReplaceTask } from "@/lib/types";

const collection = "/agent/api/v1/projects/:project/tasks";
const item = collection + "/:id";
const missing = () => HttpResponse.json({ code: "not_found", message: "Missing task" }, { status: 404 });

export function taskHandlers(seed: AgentTask[] = []) {
  const tasks = new Map(seed.map(task => [task.id, task]));
  let next = Math.max(0, ...tasks.keys()) + 1;
  function find(project: unknown, id: unknown) {
    const task = tasks.get(Number(id));
    return task?.project_id === Number(project) ? task : undefined;
  }

  async function write(request: Request, project: number, previous?: AgentTask) {
    const fields = await request.json() as ReplaceTask;
    const id = previous?.id ?? next++;
    const completed = previous?.state === "completed" && !fields.repeat &&
      previous.started_at === fields.started_at;
    // Standalone preview has no scheduler. Use a sample next occurrence for repeats.
    const scheduled = fields.repeat
      ? new Date(Date.parse(fields.started_at) + 86400000).toISOString()
      : fields.started_at;
    const task: AgentTask = {
      ...fields, id, project_id: project, agent_id: previous?.agent_id ?? id,
      session: previous?.session ?? { id, thread_id: null },
      state: completed ? "completed" : "idle",
      scheduled_at: fields.enabled && !completed ? scheduled : null,
    };
    tasks.set(id, task);
    return HttpResponse.json(task, { status: previous ? 200 : 201 });
  }

  return [
    http.get(collection, ({ params }) =>
      HttpResponse.json([...tasks.values()].filter(task => task.project_id === Number(params.project)))),
    http.post(collection, ({ params, request }) => write(request, Number(params.project))),
    http.get(item, ({ params }) => {
      const task = find(params.project, params.id);
      return task ? HttpResponse.json(task) : missing();
    }),
    http.put(item, ({ params, request }) => {
      const task = find(params.project, params.id);
      return task ? write(request, task.project_id, task) : missing();
    }),
    http.delete(item, ({ params }) => {
      const task = find(params.project, params.id);
      if (!task) return missing();
      if (task.state === "running") {
        return HttpResponse.json({ code: "agent_running", message: "Running" }, { status: 409 });
      }
      tasks.delete(task.id);
      return new HttpResponse(null, { status: 204 });
    }),
  ];
}
