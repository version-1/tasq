import {
  getApiV1Attachments,
  getGlobalSettings,
  getProjectSettings,
  patchGlobalSettings,
  patchProjectSettings,
  postApiV1ProjectsIdOperations,
  type GlobalSettingsPatch,
  type SettingsResponseData,
  getApiV1Issues,
  getApiV1IssuesId,
  getApiV1IssuesIssueIdChangeRequests,
  getApiV1IssuesIssueIdComments,
  getApiV1IssuesIssueIdArtifactsDocuments,
  getApiV1ProjectsIdArtifactsDocuments,
  getApiV1ProjectsIdArtifactsDocumentsDocumentId,
  getGetApiV1AttachmentsIdContentUrl,
  getApiV1Projects,
  getApiV1ProjectsIdWorkflow,
  getApiV1Summary,
  patchApiV1IssuesId,
  patchApiV1ProjectsIdArtifactsDocumentsDocumentId,
  postApiV1IssuesIssueIdChangeRequests,
  postApiV1Issues,
  postApiV1Projects,
  type AttachmentListResponse,
  type ChangeRequest,
  type ChangeRequestListResponse,
  type CommentListResponse,
  type CreateChangeRequestInput,
  type CreateIssueInput,
  type CreateProjectInput,
  type ErrorResponse,
  type GetApiV1IssuesParams,
  type Issue,
  type DocumentArtifact,
  type IssueListResponse,
  type IssueStatus,
  type Project,
  type ProjectWorkflow,
  type Summary,
  type UpdateIssueInput,
  type UpdateDocumentArtifactInput,
} from "@/lib/generated/issue-tracker";
import {
  getHealth,
  getAutoMerge,
  changeAutoMerge,
  type AutoMergeResponse,
  getApiV1State,
  getApiV1IssueIdentifier,
  getApiV1IssueIdentifierRunsRunIdConversations,
  type ConversationResponse,
  type ErrorResponse as OrchestratorErrorResponse,
  type IssueRuntimeResponse,
  type StateResponse,
} from "@/lib/generated/orchestrator";
import { i18n } from "@/lib/i18n";
import { toast } from "@/lib/toast";

type ApiResponse<T> = {
  data: ApiEnvelope<T> | ErrorResponse;
  status: number;
};

type ApiEnvelope<T, M = unknown> = {
  data: T;
  meta: M;
};

type ApiRequestOptions = {
  silent?: boolean;
};

type ApiErrorInfo = {
  code: string;
  message: string;
};

const noStore: RequestInit = {
  cache: "no-store",
};

export class ApiRequestError extends Error {
  readonly code: string;

  constructor(error: ApiErrorInfo) {
    super(error.message);
    this.name = "ApiRequestError";
    this.code = error.code;
  }
}

export function fetchSummary(options?: ApiRequestOptions): Promise<Summary> {
  return unwrapResponse(getApiV1Summary(noStore), options);
}

export async function isOrchestratorAvailable(): Promise<boolean> {
  try {
    const response = await getHealth({ ...noStore, signal: AbortSignal.timeout(2_000) });
    return response.status >= 200 && response.status < 300 && response.data.status === "ok";
  } catch {
    return false;
  }
}

export function createIssue(input: CreateIssueInput, options?: ApiRequestOptions): Promise<Issue> {
  return unwrapResponse(postApiV1Issues(input, noStore), options);
}

export function createChangeRequest(
  issueID: number,
  input: CreateChangeRequestInput,
  options?: ApiRequestOptions,
): Promise<ChangeRequest> {
  return unwrapResponse(postApiV1IssuesIssueIdChangeRequests(issueID, input, noStore), options);
}

export function fetchIssue(id: number, options?: ApiRequestOptions): Promise<Issue> {
  return unwrapResponse(getApiV1IssuesId(id, noStore), options);
}

export function fetchIssues(
  params: GetApiV1IssuesParams,
  options?: ApiRequestOptions,
): Promise<IssueListResponse> {
  return unwrapEnvelope<IssueListResponse>(getApiV1Issues(params, noStore), options);
}

export function fetchComments(
  issueID: number,
  cursor?: number,
  limit = 20,
  options?: ApiRequestOptions,
): Promise<CommentListResponse> {
  return unwrapEnvelope<CommentListResponse>(
    getApiV1IssuesIssueIdComments(issueID, { cursor, limit }, noStore),
    options,
  );
}

export function fetchChangeRequests(
  issueID: number,
  limit = 100,
  options?: ApiRequestOptions,
): Promise<ChangeRequestListResponse> {
  return unwrapEnvelope<ChangeRequestListResponse>(
    getApiV1IssuesIssueIdChangeRequests(issueID, { limit }, noStore),
    options,
  );
}

export function fetchIssueAttachments(
  issueID: number,
  options?: ApiRequestOptions,
): Promise<AttachmentListResponse> {
  return unwrapEnvelope<AttachmentListResponse>(
    getApiV1Attachments({ entity_type: "issue", entity_id: String(issueID) }, noStore),
    options,
  );
}

export function fetchDocumentArtifacts(issueID: number, options?: ApiRequestOptions): Promise<DocumentArtifact[]> {
  return unwrapResponse(getApiV1IssuesIssueIdArtifactsDocuments(issueID, noStore), options);
}

export function fetchProjectDocumentArtifacts(projectID: number, options?: ApiRequestOptions): Promise<DocumentArtifact[]> {
  return unwrapResponse(getApiV1ProjectsIdArtifactsDocuments(projectID, noStore), options);
}

export function fetchProjectDocumentArtifact(projectID: number, documentID: string, options?: ApiRequestOptions): Promise<DocumentArtifact> {
  return unwrapResponse(getApiV1ProjectsIdArtifactsDocumentsDocumentId(projectID, encodeURIComponent(documentID), noStore), options);
}

export function updateProjectDocumentArtifact(
  projectID: number,
  documentID: string,
  input: UpdateDocumentArtifactInput,
  options?: ApiRequestOptions,
): Promise<DocumentArtifact> {
  return unwrapResponse(patchApiV1ProjectsIdArtifactsDocumentsDocumentId(projectID, encodeURIComponent(documentID), input), options);
}

export function attachmentContentURL(id: string): string {
  return getGetApiV1AttachmentsIdContentUrl(id);
}

export function fetchProjects(options?: ApiRequestOptions): Promise<Project[]> {
  return unwrapResponse(getApiV1Projects({ includeArchived: true }, noStore), options);
}

export function fetchProjectWorkflow(
  projectID: number,
  options?: ApiRequestOptions,
): Promise<ProjectWorkflow> {
  return unwrapResponse(getApiV1ProjectsIdWorkflow(projectID, noStore), options);
}

export function createProject(input: CreateProjectInput, options?: ApiRequestOptions): Promise<Project> {
  return unwrapResponse(postApiV1Projects(input, noStore), options);
}

export type ManagedAction = "retry" | "sync" | "archive" | "restore" | "purge";

export function requestProjectAction(project: Project, action: ManagedAction): Promise<Project> {
  return unwrapResponse(postApiV1ProjectsIdOperations(project.id, { action, revision: project.revision }, noStore), { silent: true });
}

export function fetchSettings(id?: number): Promise<SettingsResponseData> {
  return unwrapResponse(id === undefined ? getGlobalSettings(noStore) : getProjectSettings(id, noStore), { silent: true });
}

export function saveSettings(patch: GlobalSettingsPatch, id?: number): Promise<SettingsResponseData> {
  return unwrapResponse(id === undefined ? patchGlobalSettings(patch, noStore) : patchProjectSettings(id, patch, noStore), { silent: true });
}


export function updateIssueStatus(
  id: number,
  status: IssueStatus,
  options?: ApiRequestOptions,
): Promise<Issue> {
  return unwrapResponse(patchApiV1IssuesId(id, { status }, noStore), options);
}

export function updateIssueDescription(
  id: number,
  description: string,
  options?: ApiRequestOptions,
): Promise<Issue> {
  const input: UpdateIssueInput = { description };
  return unwrapResponse(patchApiV1IssuesId(id, input, noStore), options);
}

export function updateIssueAutoOK(id: number, autoOk: boolean): Promise<Issue> {
  return unwrapResponse(patchApiV1IssuesId(id, { autoOk }, noStore));
}

export function fetchOrchestratorState(options?: ApiRequestOptions): Promise<StateResponse> {
  return unwrapOrchestratorResponse(getApiV1State(noStore), options);
}

export function fetchOrchestratorIssueRuntime(
  issueID: number,
  options?: ApiRequestOptions,
): Promise<IssueRuntimeResponse> {
  return unwrapOrchestratorResponse(getApiV1IssueIdentifier(`issue-${issueID}`, noStore), options);
}

export function fetchOrchestratorConversation(
  issueID: number,
  runID: string,
  options?: ApiRequestOptions,
): Promise<ConversationResponse> {
  return unwrapOrchestratorResponse(
    getApiV1IssueIdentifierRunsRunIdConversations(
      `issue-${issueID}`,
      encodeURIComponent(runID),
      noStore,
    ),
    options,
  );
}

async function unwrapResponse<T>(
  response: Promise<ApiResponse<T>>,
  options?: ApiRequestOptions,
): Promise<T> {
  const resolved = await response;
  if (resolved.status >= 400) {
    const payload = resolved.data as ErrorResponse;
    throw notifyAndCreateError(payload.error, options);
  }
  return (resolved.data as ApiEnvelope<T>).data;
}

async function unwrapEnvelope<T extends ApiEnvelope<unknown>>(
  response: Promise<{ data: T | ErrorResponse; status: number }>,
  options?: ApiRequestOptions,
): Promise<T> {
  const resolved = await response;
  if (resolved.status >= 400) {
    const payload = resolved.data as ErrorResponse;
    throw notifyAndCreateError(payload.error, options);
  }
  return resolved.data as T;
}

async function unwrapOrchestratorResponse<T>(
  response: Promise<{ data: T | OrchestratorErrorResponse; status: number }>,
  options?: ApiRequestOptions,
): Promise<T> {
  const resolved = await response;
  if (resolved.status >= 400) {
    const payload = resolved.data as OrchestratorErrorResponse;
    const code = payload.error?.code ?? "orchestrator_error";
    const message = payload.error?.message ?? "orchestrator request failed";
    throw notifyAndCreateError({ code, message }, options);
  }
  return resolved.data as T;
}

function notifyAndCreateError(error: ApiErrorInfo, options?: ApiRequestOptions): ApiRequestError {
  const requestError = new ApiRequestError(error);
  if (!options?.silent) {
    toast.error({ message: toastErrorMessage(error) });
  }
  return requestError;
}

function toastErrorMessage(error: ApiErrorInfo): string {
  const key = `toast.error.${error.code}`;
  return i18n.exists(key) ? i18n.t(key) : error.message;
}

export type AutoMergeState = AutoMergeResponse["data"];

export async function autoMerge(issueID: number, action?: "start" | "stop"): Promise<AutoMergeState> {
  const id = `issue-${issueID}`;
  const response = await unwrapOrchestratorResponse<AutoMergeResponse>(
    action ? changeAutoMerge(id, { action }) : getAutoMerge(id, noStore),
    { silent: !action },
  );
  return response.data;
}
