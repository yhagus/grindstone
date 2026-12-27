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

/** What differs between `original` and `edited`. */
export function findCategoryEdits(
  original: StatusCategoryContent,
  edited: StatusCategoryContent,
): Partial<StatusCategoryContent> {
  return {
    name: edited.name === original.name ? undefined : edited.name,
    color: edited.color === original.color ? undefined : edited.color,
    effect: edited.effect === original.effect ? undefined : edited.effect,
  };
}

/** Repeats on `current` what turned `original` into `edited`. */
export function repeatCategoryEdits(
  original: StatusCategoryContent,
  edited: StatusCategoryContent,
  current: StatusCategoryContent,
): StatusCategoryContent {
  const edits = findCategoryEdits(original, edited);
  return {
    name: edits.name ?? current.name,
    color: edits.color ?? current.color,
    effect: edits.effect ?? current.effect,
  };
}

/** Puts `ids` in the order of `arranged`. Those that it lacks come last. */
export function arrangeLike(ids: string[], arranged: string[]): string[] {
  const known = arranged.filter((id) => ids.includes(id));
  const others = ids.filter((id) => !arranged.includes(id));
  return [...known, ...others];
}

export function isSameOrder(some: string[], others: string[]): boolean {
  return some.length === others.length && some.every((id, index) => id === others[index]);
}
