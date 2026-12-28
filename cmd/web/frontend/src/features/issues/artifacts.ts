import type { Artifact } from "@/lib/types";

export function getPullRequestUrl(artifacts: readonly Artifact[]): string | undefined {
  return artifacts.find(
    (artifact) => artifact.type === "pull_request" && artifact.data_type === "url",
  )?.data_value;
}
