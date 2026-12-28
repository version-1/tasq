import type { AutoMergeState } from "@/lib/api";
import { mockSettings } from "./settings";
import { taskHandlers } from "./agent";
import { http, HttpResponse } from "msw";
import type {
  CreateChangeRequestInput,
  AutoOKResultInput,
  CreateIssueInput,
  CreateProjectInput,
  GlobalSettingsPatch,
  ProjectAction,
  ErrorResponse as IssueTrackerErrorResponse,
  IssueStatesInput,
  IssueStatus,
  Priority,
  UpdateIssueInput,
  UpdateDocumentArtifactInput,
} from "@/lib/generated/issue-tracker";
import type { ErrorResponse as OrchestratorErrorResponse } from "@/lib/generated/orchestrator";
import {
  buildOrchestratorIssueRuntime,
  buildSummary,
  completeAutoOK,
  countIssues,
  createChangeRequest,
  createComment,
  createIssue,
  createProject,
  getOrchestratorConversation,
  getIssue,
  getProjectDocumentArtifact,
  listDocumentArtifacts,
  listProjectDocumentArtifacts,
  getProjectWorkflow,
  listChangeRequests,
  listComments,
  listIssueStates,
  listIssues,
  listProjects,
  mockOperation,
  updateIssue,
  updateProjectDocumentArtifact,
  resumeAutoOK,
} from "./state";

const apiBase = "/tracker/api/v1";
const orchestratorBase = "/orchestrator/api/v1";
const scenario = new URLSearchParams(globalThis.location?.search).get("autoMerge");
const mergeStates = new Map<string, AutoMergeState>();
const scenarios = ["idle", "busy", "no_session", "pending", "running", "stopping", "unverified", "invalid"] as const;
const initialMerge = scenarios.find(state => state === scenario) ?? "idle";
const mergePath = `${orchestratorBase}/:issueIdentifier/auto-merge`;

export const handlers = [
  http.get(mergePath, ({ params }) => {
    if (scenario === "offline") return HttpResponse.error();
    return jsonOk(mergeStates.get(String(params.issueIdentifier)) ?? initialMerge);
  }),
  http.post(mergePath, async ({ params, request }) => {
    const id = String(params.issueIdentifier);
    const current = mergeStates.get(id) ?? initialMerge;
    const { action } = await request.json() as { action: string };
    if (action === "start" && (current === "idle" || current === "unverified")) {
      mergeStates.set(id, "pending");
    } else if (action === "stop" && current === "pending") {
      mergeStates.set(id, "idle");
    } else if (action === "stop" && current === "running") {
      mergeStates.set(id, "stopping");
      setTimeout(() => mergeStates.set(id, "unverified"), 4000);
    } else {
      return orchestratorError("unavailable", "Auto Merge unavailable", 400);
    }
    return jsonOk(mergeStates.get(id));
  }),
  ...taskHandlers(),
  http.get(`${apiBase}/health`, () => {
    return jsonOk({ status: "ok" });
  }),

  http.get("/orchestrator/health", () => {
    return HttpResponse.json({ status: "ok" });
  }),

  http.get(`${apiBase}/summary`, () => {
    for (const issue of listIssues()) resumeAutoOK(issue.id);
    return jsonOk(buildSummary());
  }),

  ...["/settings", "/projects/:id/settings"].flatMap(path => [
    http.get(apiBase + path, ({ params }) => jsonOk(mockSettings(numericParam(params.id)))),
    http.patch(apiBase + path, async ({ params, request }) =>
      jsonOk(mockSettings(numericParam(params.id), await request.json() as GlobalSettingsPatch))),
  ]),

  http.post(`${apiBase}/projects/:id/operations`, async ({ params, request }) => {
    const project = mockOperation(numericParam(params.id), await request.json() as ProjectAction);
    return project ? jsonOk(project) : jsonError("projects.conflict", "Stale project operation", 409);
  }),

  http.get(`${apiBase}/projects`, ({ request }) => {
    const all = new URL(request.url).searchParams.get("includeArchived") === "true";
    return jsonOk(listProjects().filter(p => all || !["archived", "deleting"].includes(p.status)));
  }),

  http.post(`${apiBase}/projects`, async ({ request }) => {
    const input = await request.json() as CreateProjectInput;
    const project = createProject(input);

    if (!project) {
      return jsonError("projects.create.invalid_input", "Provide a project name, a unique key, and either a location or a remote.", 400);
    }

    return jsonOk(project, 201);
  }),

  http.get(`${apiBase}/projects/:id/workflow`, ({ params }) => {
    const id = numericParam(params.id);
    const workflow = getProjectWorkflow(id);

    if (!workflow) {
      return jsonError("projects.workflow.not_found", `Workflow for project ${id} was not found.`, 404);
    }

    return jsonOk(workflow);
  }),

  http.get(`${apiBase}/issues`, ({ request }) => {
    const url = new URL(request.url);
    const projectID = optionalNumber(url.searchParams.get("project_id"));
    const projectIDs = parseNumbers(url.searchParams.get("project_ids"));
    const priorities = parsePriorities(url.searchParams.get("priorities"));
    const states = parseStates(url.searchParams.get("states"));
    const assignee = optionalString(url.searchParams.get("assignee"));
    const search = optionalString(url.searchParams.get("search"));
    const limit = optionalNumber(url.searchParams.get("limit"));
    const offset = limit === undefined ? 0 : (optionalNumber(url.searchParams.get("offset")) ?? 0);
    const sortBy = parseIssueSortBy(url.searchParams.get("sort_by"));
    const sortDirection = parseSortDirection(url.searchParams.get("sort_direction"));
    const filters = { assignee, limit, offset, priorities, projectID, projectIDs, search, sortBy, sortDirection, states };
    const total = countIssues({ assignee, priorities, projectID, projectIDs, search, states });
    const nextOffset = limit && offset + limit < total ? offset + limit : null;

    return jsonOk(listIssues(filters), 200, { limit: limit ?? 0, offset, total, nextOffset });
  }),

  http.post(`${apiBase}/issues`, async ({ request }) => {
    const input = await request.json() as CreateIssueInput;
    const issue = createIssue(input);

    if (!issue) {
      return jsonError("issues.create.invalid_input", "Issue title and projectId are required.", 400);
    }

    return jsonOk(issue, 201);
  }),

  http.post(`${apiBase}/issues/states`, async ({ request }) => {
    const input = await request.json() as IssueStatesInput;
    return jsonOk(listIssueStates(input.ids));
  }),

  http.get(`${apiBase}/issues/:id`, ({ params }) => {
    const id = numericParam(params.id);
    const issue = getIssue(id);

    if (!issue) {
      return jsonError("issues.get.not_found", `Issue ${id} was not found.`, 404);
    }

    return jsonOk(issue);
  }),

  http.patch(`${apiBase}/issues/:id`, async ({ params, request }) => {
    const id = numericParam(params.id);
    const input = await request.json() as UpdateIssueInput;
    const issue = updateIssue(id, input);

    if (!issue) {
      return jsonError("issues.update.not_found", `Issue ${id} was not found.`, 404);
    }

    return jsonOk(resumeAutoOK(id) ?? issue);
  }),

  http.get(`${apiBase}/issues/:issueId/artifacts/documents`, ({ params }) => {
    const documents = listDocumentArtifacts(numericParam(params.issueId));
    return documents ? jsonOk(documents) : jsonError("document_artifacts.list.not_found", "Issue was not found.", 404);
  }),

  http.get(`${apiBase}/projects/:projectId/artifacts/documents`, ({ params }) => {
    const documents = listProjectDocumentArtifacts(numericParam(params.projectId));
    return documents ? jsonOk(documents) : jsonError("document_artifacts.list.not_found", "Project was not found.", 404);
  }),

  http.get(`${apiBase}/projects/:projectId/artifacts/documents/:documentId`, ({ params }) => {
    const document = getProjectDocumentArtifact(numericParam(params.projectId), stringParam(params.documentId));
    return document ? jsonOk(document) : jsonError("document_artifacts.get.not_found", "Document was not found.", 404);
  }),

  http.patch(`${apiBase}/projects/:projectId/artifacts/documents/:documentId`, async ({ params, request }) => {
    try {
      const input = await request.json() as UpdateDocumentArtifactInput;
      const document = updateProjectDocumentArtifact(numericParam(params.projectId), stringParam(params.documentId), input);
      return document ? jsonOk(document) : jsonError("document_artifacts.update.not_found", "Document was not found.", 404);
    } catch (error) {
      return jsonError("document_artifacts.update.invalid_request", error instanceof Error ? error.message : "Invalid document update.", 400);
    }
  }),

  http.post(`${apiBase}/issues/:id/auto-ok-result`, async ({ params, request }) => {
    try {
      const input = await request.json() as AutoOKResultInput;
      const issue = completeAutoOK(numericParam(params.id), input);
      return issue ? jsonOk(issue) : jsonError("issues.auto_ok.not_found", "Issue was not found.", 404);
    } catch (error) {
      return jsonError("issues.auto_ok.invalid_request", error instanceof Error ? error.message : "Invalid Auto OK result.", 400);
    }
  }),

  http.get(`${apiBase}/issues/:issueId/comments`, ({ params, request }) => {
    const issueID = numericParam(params.issueId);
    const url = new URL(request.url);
    const cursor = optionalNumber(url.searchParams.get("cursor")) ?? 0;
    const limit = optionalNumber(url.searchParams.get("limit")) ?? 20;
    const response = listComments(issueID, cursor, limit);

    if (!response) {
      return jsonError("comments.list.issue_not_found", `Issue ${issueID} was not found.`, 404);
    }

    return HttpResponse.json(response);
  }),

  http.post(`${apiBase}/issues/:issueId/comments`, async ({ params, request }) => {
    const issueID = numericParam(params.issueId);
    const input = await request.json() as { author: string; body: string; type?: "progress" | "blocker" | "handoff" | "general" };
    const comment = createComment(issueID, input);

    if (!comment) {
      return jsonError("comments.create.invalid_input", "Comment body, author, and issueId are required.", 400);
    }

    return jsonOk(comment, 201);
  }),

  http.post(`${apiBase}/issues/:issueId/change-requests`, async ({ params, request }) => {
    const issueID = numericParam(params.issueId);
    const input = await request.json() as CreateChangeRequestInput;
    const changeRequest = createChangeRequest(issueID, input);

    if (!changeRequest) {
      return jsonError("change_requests.create.invalid_input", "Change request body, author, and issueId are required.", 400);
    }

    return jsonOk(changeRequest, 201);
  }),

  http.get(`${apiBase}/issues/:issueId/change-requests`, ({ params, request }) => {
    const issueID = numericParam(params.issueId);
    const url = new URL(request.url);
    const limit = optionalNumber(url.searchParams.get("limit")) ?? 100;
    const response = listChangeRequests(issueID, limit);

    if (!response) {
      return jsonError("change_requests.list.issue_not_found", `Issue ${issueID} was not found.`, 404);
    }

    return HttpResponse.json(response);
  }),

  http.get(`${orchestratorBase}/:issueIdentifier`, ({ params }) => {
    const issueID = issueIDFromIdentifier(params.issueIdentifier);
    if (!issueID) {
      return orchestratorError("invalid_issue_identifier", "issue identifier must use issue-<id>", 400);
    }

    const runtime = buildOrchestratorIssueRuntime(issueID);
    if (!runtime) {
      return orchestratorError("issue_not_found", `Issue ${issueID} was not found.`, 404);
    }

    return HttpResponse.json(runtime);
  }),

  http.get(`${orchestratorBase}/:issueIdentifier/runs/:runId/conversations`, ({ params }) => {
    const issueID = issueIDFromIdentifier(params.issueIdentifier);
    const runID = stringParam(params.runId);
    if (!issueID) {
      return orchestratorError("invalid_issue_identifier", "issue identifier must use issue-<id>", 400);
    }
    if (!runID) {
      return orchestratorError("invalid_run_id", "run id is required", 400);
    }

    const conversation = getOrchestratorConversation(issueID, runID);
    if (!conversation) {
      return orchestratorError("run_not_found", "run not found", 404);
    }

    return HttpResponse.json(conversation);
  }),
];

function jsonOk<T>(data: T, status = 200, meta: Record<string, unknown> = {}) {
  return HttpResponse.json({ data, meta }, { status });
}

function jsonError(code: string, message: string, status: 400 | 404 | 409 | 500) {
  const body: IssueTrackerErrorResponse = {
    error: { code, message },
    meta: {},
  };

  return HttpResponse.json(body, { status });
}

function orchestratorError(code: string, message: string, status: 400 | 404 | 500) {
  const body: OrchestratorErrorResponse = {
    error: { code, message },
  };

  return HttpResponse.json(body, { status });
}

function parseStates(value: string | null): IssueStatus[] | undefined {
  if (!value) {
    return undefined;
  }

  return value.split(",").filter(Boolean) as IssueStatus[];
}

function parsePriorities(value: string | null): Priority[] | undefined {
  if (!value) {
    return undefined;
  }

  return value.split(",").filter(Boolean) as Priority[];
}

function parseNumbers(value: string | null): number[] | undefined {
  if (!value) {
    return undefined;
  }

  return value
    .split(",")
    .map((item) => optionalNumber(item))
    .filter((item): item is number => item !== undefined);
}

function optionalNumber(value: string | null): number | undefined {
  if (!value) {
    return undefined;
  }

  const parsed = Number.parseInt(value, 10);
  return Number.isFinite(parsed) ? parsed : undefined;
}

function optionalString(value: string | null): string | undefined {
  const trimmed = value?.trim() ?? "";
  return trimmed === "" ? undefined : trimmed;
}

function parseIssueSortBy(value: string | null): "id" | "priority" | "created_at" | "updated_at" | undefined {
  if (value === "id" || value === "priority" || value === "created_at" || value === "updated_at") {
    return value;
  }
  return undefined;
}

function parseSortDirection(value: string | null): "asc" | "desc" | undefined {
  if (value === "asc" || value === "desc") {
    return value;
  }
  return undefined;
}

function numericParam(value: string | readonly string[] | undefined): number {
  const rawValue = Array.isArray(value) ? value[0] : value;
  const parsed = Number.parseInt(rawValue ?? "", 10);
  return Number.isFinite(parsed) ? parsed : 0;
}

function stringParam(value: string | readonly string[] | undefined): string {
  return Array.isArray(value) ? value[0] ?? "" : value ?? "";
}

function issueIDFromIdentifier(value: string | readonly string[] | undefined): number | null {
  const identifier = stringParam(value);
  const match = /^issue-([1-9][0-9]*)$/.exec(identifier);
  if (!match) {
    return null;
  }
  return Number.parseInt(match[1], 10);
}
