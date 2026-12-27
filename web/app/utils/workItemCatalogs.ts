import type { components } from "../generated/api";

export type WorkItemType = components["schemas"]["v1WorkItemTypeView"];
export type WorkItemPriority = components["schemas"]["v1WorkItemPriorityView"];
export type ProjectLabel = components["schemas"]["v1LabelView"];

/** What the work items of one project can be. */
export type ProjectWorkItemSettings = components["schemas"]["v1WorkItemSettings"];

export type WorkItemTypeContent = Pick<WorkItemType, "name" | "icon" | "color" | "description">;
export type WorkItemPriorityContent = Pick<WorkItemPriority, "name" | "icon" | "color">;
export type ProjectLabelContent = Pick<ProjectLabel, "name" | "color">;

/** How many types and priorities a workspace can have, and labels a project. */
export const MOST_WORK_ITEM_TYPES = 100;
export const MOST_WORK_ITEM_PRIORITIES = 50;
export const MOST_PROJECT_LABELS = 500;
