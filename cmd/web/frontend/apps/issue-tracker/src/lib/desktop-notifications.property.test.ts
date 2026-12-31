import { expect, it } from "vitest";
import fc from "../../../../test/property";
import { storyIssue } from "@/stories/fixtures";
import { issueStatuses, type IssueStatus, type Summary } from "./types";
import { notificationChanges, snapshot } from "./desktop-notifications";

function summary(statuses: IssueStatus[]): Summary {
  return {
    generatedAt: "2026-12-31T01:00:00Z",
    columns: issueStatuses.map(status => ({
      status,
      title: status,
      issues: statuses.flatMap((value, id) =>
        value === status ? [{ ...storyIssue(), id, status }] : [],
      ),
    })),
  };
}

it("reports each existing issue entering review or blocked once regardless of column order", () => {
  const statuses = fc.array(fc.constantFrom(...issueStatuses), { maxLength: 20 });
  fc.assert(fc.property(statuses, statuses, (before, after) => {
    const expected = before.flatMap((status, id) =>
      status !== after[id] && ["review", "blocked"].includes(after[id]) ? [id] : [],
    );
    const next = summary(after);
    next.columns.reverse();
    const changes = notificationChanges(snapshot(summary(before)), next);
    expect(changes.map(issue => issue.id).sort((a, b) => a - b)).toEqual(expected);
    expect(notificationChanges(snapshot(next), next)).toEqual([]);
  }));
});
