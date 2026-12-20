import { Graph, layout } from "@dagrejs/dagre";
import type { IssueSummary, IssueStatus } from "@/lib/types";

export const width = 268;
export const height = 136;

export function topology(issues: IssueSummary[]) {
  const ids = new Set(issues.map((i) => i.id));
  return JSON.stringify(
    issues
      .map(({ id, dependency_ids }) => ({
        id,
        parents: dependency_ids.filter((p) => ids.has(p)).sort((a, b) => a - b),
      }))
      .sort((a, b) => a.id - b.id),
  );
}

type Row = { id: number; parents: number[] };
type Links = Row & { children: number[] };

export function buildGraph(key: string) {
  const rows: Row[] = JSON.parse(key);
  const links = new Map(rows.map((row) => [row.id, { ...row, children: [] as number[] }]));
  for (const row of rows) for (const p of row.parents) links.get(p)!.children.push(row.id);
  const seen = new Set<number>();
  const groups: number[][] = [];
  for (const { id } of rows) {
    if (seen.has(id)) continue;
    const group = [id];
    seen.add(id);
    for (const current of group) {
      const { parents, children } = links.get(current)!;
      for (const next of [...parents, ...children])
        if (!seen.has(next)) {
          seen.add(next);
          group.push(next);
        }
    }
    const root = group.find((n) => !links.get(n)!.parents.length) ?? id;
    groups.push([root, ...group.filter((n) => n !== root)]);
  }
  return { links, groups };
}

export function positionGraph(key: string) {
  const rows: Row[] = JSON.parse(key);
  const graph = new Graph()
    .setGraph({ rankdir: "LR", nodesep: 32, ranksep: 84 })
    .setDefaultEdgeLabel(() => ({}));
  for (const row of rows) graph.setNode(String(row.id), { width, height });
  for (const row of rows) for (const p of row.parents) graph.setEdge(String(p), String(row.id));
  layout(graph);
  return new Map(
    rows.map(({ id }) => {
      const { x, y } = graph.node(String(id));
      return [id, { x: x - width / 2, y: y - height / 2 }];
    }),
  );
}

export function trace(links: Map<number, Links>, start: number) {
  const nodes = new Set([start]),
    edges = new Set<string>();
  for (const direction of ["parents", "children"] as const) {
    const queue = new Set([start]);
    for (const id of queue)
      for (const other of links.get(id)?.[direction] ?? []) {
        queue.add(other);
        nodes.add(other);
        edges.add(direction === "parents" ? other + "-" + id : id + "-" + other);
      }
  }
  return { nodes, edges };
}

export function summarize(tasks: IssueSummary[]) {
  const count = tasks.filter((i) => ["done", "duplicate", "cancelled"].includes(i.status)).length;
  const complete = count === tasks.length;
  const rank = tasks.some((i) => i.status === "blocked")
    ? 0
    : complete
      ? 3
      : tasks.some((i) => ["in_progress", "review", "failed"].includes(i.status))
        ? 1
        : 2;
  return { tasks, count, complete, rank };
}

export function edgeStyle(status: IssueStatus) {
  switch (status) {
    case "done":
      return { stroke: "var(--status-done-accent)" };
    case "in_progress":
      return { stroke: "var(--status-in-progress-accent)" };
    case "failed":
    case "blocked":
      return { stroke: "var(--danger)" };
    case "review":
      return { stroke: "var(--status-review-accent)" };
    case "duplicate":
    case "cancelled":
      return { stroke: "var(--border)" };
    default:
      return { stroke: "var(--status-muted-accent)", strokeDasharray: "6 5" };
  }
}
