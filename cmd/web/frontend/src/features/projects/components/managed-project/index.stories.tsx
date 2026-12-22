import { projectFixtures } from "@/mocks/fixtures/projects";
import { ManagedProject } from "./index";

export default { title: "Features/Projects/ManagedProject", component: ManagedProject };
const project = { ...projectFixtures[0], remote: "https://example.org/demo.git" };
export const Ready = { args: { project, refresh: async () => {} } };
export const Failed = { args: { ...Ready.args, project: { ...project, status: "failed", failureReason: "Clone failed" } } };
