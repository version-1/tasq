import { expect, it } from "vitest";
import { storyIssue } from "@/stories/fixtures";
import { buildGraph, positionGraph, topology, trace, summarize, edgeStyle } from "./graph";

const issues = [[], [1], [1], [2, 3], [], [5], []].map((dependency_ids, i) => ({
  ...storyIssue(),
  id: i + 1,
  dependency_ids,
  status: i === 1 ? ("blocked" as const) : ("done" as const),
}));
const key = topology(issues);
const { groups, links } = buildGraph(key);
it("separates connected groups and keeps completed ancestors in active work", () => {
  expect(groups).toEqual([[1, 2, 3, 4], [5, 6], [7]]);
  expect(summarize(issues.slice(0, 4))).toMatchObject({ count: 3, complete: false, rank: 0 });
  expect(summarize(issues.slice(4, 6)).complete).toBe(true);
});
it("follows each direction independently across forks and joins", () => {
  const path = trace(links, 2);
  expect([...path.nodes].sort()).toEqual([1, 2, 4]);
  expect([...path.edges]).toEqual(["1-2", "2-4"]);
  expect(trace(links, 4).edges.size).toBe(4);
});
it("keeps ranks and layout keys stable across status changes and reordering", () => {
  const positions = positionGraph(key);
  expect(positions.get(1)!.x).toBeLessThan(positions.get(2)!.x);
  expect(positions.get(2)!.x).toBe(positions.get(3)!.x);
  expect(positions.get(4)!.x).toBeGreaterThan(positions.get(3)!.x);
  expect(topology(issues.map((i) => ({ ...i, status: "ready" as const })).reverse())).toBe(key);
  expect(edgeStyle("ready")).toHaveProperty("strokeDasharray");
  expect(edgeStyle("blocked").stroke).toBe("var(--danger)");
});
