import { expect, it } from "vitest";
import { storyIssue } from "@/stories/fixtures";
import fc from "../../../../../../../test/property";
import { buildGraph, topology } from "./graph";

it("keeps each visible issue once and preserves edges regardless of input order", () => {
  const dependencies = fc.array(fc.uniqueArray(fc.integer({ min: 1, max: 12 })), { maxLength: 12 });
  fc.assert(fc.property(dependencies, rows => {
    const issues = rows.map((parents, index) => ({
      ...storyIssue(),
      id: index + 1,
      dependency_ids: parents.filter(id => id > index + 1),
    }));
    const key = topology(issues);
    const reversed = issues.map(issue => ({
      ...issue, dependency_ids: [...issue.dependency_ids].reverse(),
    })).reverse();
    expect(topology(reversed)).toBe(key);

    const { groups, links } = buildGraph(key);
    expect(groups.flat().sort((a, b) => a - b)).toEqual(issues.map(issue => issue.id));
    for (const { id, dependency_ids } of issues) {
      const visible = dependency_ids.filter(parent => parent <= issues.length);
      expect(links.get(id)?.parents).toEqual(visible.sort((a, b) => a - b));
      for (const parent of visible) expect(links.get(parent)?.children).toContain(id);
    }
  }));
});
