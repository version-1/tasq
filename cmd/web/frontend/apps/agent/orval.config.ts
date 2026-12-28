import { defineConfig } from "orval";

export default defineConfig({
  agent: {
    input: {
      target: "../../../../../docs/openapi/agent.yml",
      override: { transformer: "../issue-tracker/scripts/agent-schema.cjs" },
    },
    output: { client: "fetch", target: "src/lib/generated/agent.ts" },
    hooks: { afterAllFilesWrite: "node ../issue-tracker/scripts/trim-client.mjs src/lib/generated/agent.ts" },
  },
});
