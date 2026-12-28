import type { Artifact } from "@/lib/types";

// Simulate a newer server returning an artifact type unknown to this client.
const report: Artifact = {
  type: "report" as Artifact["type"],
  data_type: "url",
  data_value: "https://example.com/report",
};

export const casesWithoutPullRequest = [
  { scenario: "no artifacts", artifacts: [] },
  { scenario: "only an unrelated URL", artifacts: [report] },
];
