import type { GlobalSettingsPatch, ResolvedSettings } from "@/lib/types";

export const defaults: ResolvedSettings = {
  model: "", reasoning_effort: "", prompt: "", base: "", max_concurrent_agents: 10,
  read_timeout_ms: 5000, turn_timeout_ms: 3600000, stall_timeout_ms: 300000, hook_timeout_ms: 60000,
  after_create: "", before_run: "", after_run: "", before_remove: "",
  managed_root: "/home/demo/.tasq/projects", branch_template: "tasq/{project_slug}/issue-{issue_id}", retention_days: 7,
};

const overridesByID = new Map<number, GlobalSettingsPatch>();

export function mockSettings(id: number, patch: GlobalSettingsPatch = {}) {
  const overrides = { ...overridesByID.get(id), ...patch };
  for (const key of Object.keys(overrides) as (keyof GlobalSettingsPatch)[]) {
    if (overrides[key] === null) delete overrides[key];
  }
  overridesByID.set(id, overrides);
  return { overrides, effective: { ...defaults, ...overridesByID.get(0), ...overrides } };
}
