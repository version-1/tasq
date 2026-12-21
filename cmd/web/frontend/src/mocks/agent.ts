import { http, HttpResponse } from "msw";
import type { AgentRun, AgentTask, ReplaceTask } from "@/lib/types";

const collection = "/agent/api/v1/projects/:project/tasks";
const item = collection + "/:id";
const missing = () => HttpResponse.json({ code: "not_found", message: "Missing task" }, { status: 404 });

export function taskHandlers(seed: AgentTask[] = [], history: AgentRun[] = []) {
  const runs = [...history];
  let nextRun = Math.max(0, ...runs.map(run => run.id)) + 1;
  const conflict = () => HttpResponse.json({ code: "agent_busy" }, { status: 409 });
  const tasks = new Map(seed.map(task => [task.id, { ...task }]));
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
    if (previous?.active_run_id) {
      if (previous.state === "queued" && !fields.enabled) {
        cancel(previous);
      } else {
        task.state = previous.state;
        task.active_run_id = previous.active_run_id;
      }
    }
    tasks.set(id, task);
    return HttpResponse.json(task, { status: previous ? 200 : 201 });
  }

  function cancel(task: AgentTask) {
    const index = runs.findIndex(run => run.task_id === task.id && run.id === task.active_run_id);
    if (index < 0) return conflict();
    const run: AgentRun = {
      ...runs[index], status: "cancelled", finished_at: new Date().toISOString(),
    };
    runs[index] = run;
    delete task.active_run_id;
    task.state = task.repeat || task.scheduled_at ? "idle" : "completed";
    return HttpResponse.json(run);
  }

  return [
    http.get(item + "/runs", ({ params }) => {
      const task = find(params.project, params.id);
      return task ? HttpResponse.json(runs.filter(run => run.task_id === task.id)) : missing();
    }),
    http.post(item + "/runs", ({ params }) => {
      const task = find(params.project, params.id);
      if (!task) return missing();
      if (!task.enabled || task.active_run_id) return conflict();
      const run: AgentRun = {
        id: nextRun++, task_id: task.id, trigger: "manual", status: "queued",
        created_at: new Date().toISOString(),
      };
      runs.unshift(run);
      task.state = "queued";
      task.active_run_id = run.id;
      return HttpResponse.json(run, { status: 202 });
    }),
    http.post(item + "/runs/:run/cancel", ({ params }) => {
      const task = find(params.project, params.id);
      if (!task) return missing();
      return task.active_run_id === Number(params.run) ? cancel(task) : conflict();
    }),
    http.post(item + "/session/reset", ({ params }) => {
      const task = find(params.project, params.id);
      if (!task) return missing();
      if (task.state === "running") return conflict();
      task.session = { ...task.session, thread_id: null };
      return HttpResponse.json(task);
    }),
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
