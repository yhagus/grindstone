import type { StandardWorkItemField, WorkItemFieldKey } from "./workItems";

/**
 * The key under which `editableFields` names each field. In a file without imports at
 * runtime, because `approvalPolicies.ts` reads it while the modules load.
 */
export const WORK_ITEM_FIELD_KEYS = {
  title: "title",
  description: "description",
  typeId: "type",
  priorityId: "priority",
  estimateId: "estimate",
  labelIds: "labels",
  assignees: "assignees",
  primaryAssigneeId: "primary_assignee",
  startDate: "start_date",
  dueDate: "due_date",
  reviewLink: "review_link",
} as const satisfies Record<StandardWorkItemField, WorkItemFieldKey>;
