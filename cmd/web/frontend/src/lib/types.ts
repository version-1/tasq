import {
  IssueStatus as IssueStatusValues,
  Priority as PriorityValues,
  type Attachment,
  type AttachmentListResponse,
  type Artifact,
  type DocumentArtifact,
  type UpdateDocumentArtifactInput,
  type DocumentArtifactListResponse,
  type ChangeRequest,
  type ChangeRequestListResponse,
  type ChangeRequestStatus,
  type Column,
  type Comment,
  type CommentListMeta,
  type CommentListResponse,
  type CreateChangeRequestInput,
  type CreateProjectInput,
  type CommentType,
  type CreateIssueInput,
  type GetApiV1IssuesParams,
  type Issue,
  type IssueListResponse,
  type IssueStatus,
  type IssueSummary,
  type Priority,
  type Project,
  type ProjectWorkflow,
  type ProjectWorkflowFrontmatter,
  type QueueStatus,
  type Summary,
} from "@/lib/generated/issue-tracker";
import type {
  ConversationEvent,
  ConversationResponse,
  IssueRunSummary,
  IssueRuntimeResponse,
  RunSummary,
  StateResponse,
  TokenSummary,
} from "@/lib/generated/orchestrator";

export const issueStatuses = Object.values(IssueStatusValues);
export const priorities = Object.values(PriorityValues);

export type OrchestratorTokenSummary = TokenSummary;
export type OrchestratorRunSummary = RunSummary;
export type OrchestratorState = StateResponse;
export type OrchestratorIssueRun = IssueRunSummary;
export type OrchestratorIssueRuntime = IssueRuntimeResponse;
export type OrchestratorConversationEvent = ConversationEvent;
export type OrchestratorConversation = ConversationResponse;

export type {
  Attachment,
  AttachmentListResponse,
  Artifact,
  DocumentArtifact,
  UpdateDocumentArtifactInput,
  DocumentArtifactListResponse,
  ChangeRequest,
  ChangeRequestListResponse,
  ChangeRequestStatus,
  Column,
  Comment,
  CommentListMeta,
  CommentListResponse,
  CreateChangeRequestInput,
  CreateProjectInput,
  CommentType,
  CreateIssueInput,
  GetApiV1IssuesParams,
  Issue,
  IssueListResponse,
  IssueStatus,
  IssueSummary,
  Priority,
  Project,
  ProjectWorkflow,
  ProjectWorkflowFrontmatter,
  QueueStatus,
  Summary,
};

export type { GlobalSettingsPatch, SettingsResponseData, ResolvedSettings } from "@/lib/generated/issue-tracker";
export type { Task as AgentTask, Run as AgentRun, ReplaceTask } from "./generated/agent";
