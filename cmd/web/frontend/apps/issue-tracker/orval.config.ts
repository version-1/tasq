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
  agent: {
    hooks: { afterAllFilesWrite: "node scripts/trim-client.mjs src/lib/generated/agent.ts" },
    input: { target: "../../../../../docs/openapi/agent.yml", override: { transformer: "./scripts/agent-schema.cjs" } },
    output: { baseUrl: "/agent", clean: false, client: "fetch", target: "src/lib/generated/agent.ts" },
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
