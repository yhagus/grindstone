import type { components } from "../generated/api";

export type StatusCategory = components["schemas"]["v1StatusCategoryView"];
/** How reports count the work in a category. */
export type CategoryEffect = StatusCategory["effect"];

/** What users edit of a category. */
export type StatusCategoryContent = Pick<StatusCategory, "name" | "color" | "effect">;

type CategoryFlags = Pick<StatusCategory, "isStarted" | "isCompleted" | "isCancelled">;

/** How many categories a workspace can have. */
export const MOST_STATUS_CATEGORIES = 100;

/** The flags that give a category `effect`. At most one of them is ever set. */
export function toCategoryFlags(effect: CategoryEffect): CategoryFlags {
  return {
    isStarted: effect === "in_progress",
    isCompleted: effect === "completed",
    isCancelled: effect === "cancelled",
  };
}
