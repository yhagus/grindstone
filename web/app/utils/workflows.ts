import type { components } from "../generated/api";
import { FIRST_COLOR } from "./colors";
import type { StatusCategory } from "./statusCategories";
import { ROLE_READING_PERMISSIONS } from "./workspaceRoles";
import type { WorkspacePermission } from "./workspaceRoles";

/** A workflow with its statuses in their order. One `updatedAt` covers both. */
export type Workflow = components["schemas"]["v1WorkflowView"];
export type WorkflowStatus = Workflow["statuses"][number];
/** The workflow that counts in a list, and where it comes from. */
export type ListWorkflow = components["schemas"]["v1ListWorkflowView"];

/** What users edit of a workflow itself. */
export type WorkflowDetails = Pick<Workflow, "name" | "description">;
/** What a change of a workflow itself can contain. */
export type WorkflowSettings = WorkflowDetails & Pick<Workflow, "childrenPolicy">;
/** What users edit of a status. */
export type WorkflowStatusContent = Pick<WorkflowStatus, "name" | "color" | "categoryId">;

/** The statuses in which work can start. Without one for that, it is the first one. */
export function listInitialStatuses({ statuses }: Workflow): WorkflowStatus[] {
  const initial = statuses.filter(({ effect }) => effect === "not_started");
  return initial.length > 0 ? initial : statuses.slice(0, 1);
}

/** How many statuses a workflow can have. */
export const MOST_WORKFLOW_STATUSES = 100;

/** Each of them lets a member read the workflows when they have it in only one project or list. */
export const WORKFLOW_READING_PERMISSIONS_ANYWHERE: readonly WorkspacePermission[] = [
  "membership.assign_roles",
  "project.update",
  "list.update",
  "automation.manage",
];

/** Each of them lets a member read the workflows when they have it in the whole workspace. */
export const WORKFLOW_READING_PERMISSIONS: readonly WorkspacePermission[] = [
  "workflow.manage",
  ...ROLE_READING_PERMISSIONS,
  "project.create",
  "project.update",
  "list.update",
  "automation.manage",
];

/** A status that the user has not described yet. It starts in the first category. */
export function startStatus(categories: readonly StatusCategory[]): WorkflowStatusContent {
  return { name: "", color: FIRST_COLOR, categoryId: categories[0]?.id ?? "" };
}
