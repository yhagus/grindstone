import type { components } from "../generated/api";
import type { CategoryEffect } from "./statusCategories";

/** How far a set of work items is, such as those of a project. */
export type ItemProgress = components["schemas"]["v1ItemProgress"];

export interface EffectCount {
  effect: CategoryEffect;
  count: number;
  /** The class with the color of its icon. */
  color: string;
}

/** How many work items people still count on. */
export function countWantedItems({ total, cancelled }: ItemProgress): number {
  return total - cancelled;
}

/** How many work items somebody still has to finish. */
export function countUnfinishedItems({ notStarted, inProgress }: ItemProgress): number {
  return notStarted + inProgress;
}

/** The number of work items by how their status counts. */
export function countByEffect({
  completed,
  inProgress,
  notStarted,
  cancelled,
}: ItemProgress): EffectCount[] {
  return [
    { effect: "completed", count: completed, color: "text-success" },
    { effect: "in_progress", count: inProgress, color: "text-theme-text" },
    { effect: "not_started", count: notStarted, color: "text-muted-foreground" },
    { effect: "cancelled", count: cancelled, color: "text-muted-foreground" },
  ];
}
