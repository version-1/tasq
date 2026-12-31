import { defineConfig } from "orval";

export default defineConfig({
  issueTracker: {
    hooks: {
      afterAllFilesWrite: "node scripts/trim-client.mjs src/lib/generated/issue-tracker.ts",
    },
    input: {
      target: "../../../../../docs/openapi/issue-tracker.yml",
    },
    output: {
      baseUrl: "/tracker",
      clean: true,
      client: "fetch",
      target: "src/lib/generated/issue-tracker.ts",
    },
  },
  orchestrator: {
    hooks: { afterAllFilesWrite: "node scripts/trim-client.mjs src/lib/generated/orchestrator.ts" },
    input: {
      target: "../../../../../docs/openapi/orchestrator.yml",
    },
    output: {
      baseUrl: "/orchestrator",
      clean: false,
      client: "fetch",
      target: "src/lib/generated/orchestrator.ts",
    },
  },
});
