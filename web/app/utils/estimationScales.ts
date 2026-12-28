import type { components } from "../generated/api";
import type { CatalogContent } from "./catalogs";
import { isDraftEntry, rebaseEntries, startDraftId } from "./draftEntries";
import { rebaseContent } from "./edits";
import type { Locale } from "./locale";

/** What a project can estimate its work with. */
export type EstimationScale = components["schemas"]["v1EstimationScaleView"];
export type EstimationKind = EstimationScale["kind"];
export type EstimationUnit = NonNullable<EstimationScale["unit"]>;

/** A value in the form of a scale. A new one has an ID from `startEstimationValue()`. */
export interface EstimationValueContent {
  id: string;
  label: string;
  /** As the user typed it. Empty for none. */
  amount: string;
}

/** What the form of a scale edits. The kind is fixed once the scale exists. */
export type EstimationScaleContent = CatalogContent & {
  kind: EstimationKind;
  /** In their order. */
  values: EstimationValueContent[];
};

/** How far a set of work items is, such as those of a project. */
export type ItemProgress = components["schemas"]["v1ItemProgress"];

/** How many work items people still count on. */
export function countWantedItems({ total, cancelled }: ItemProgress): number {
  return total - cancelled;
}

/** How many work items somebody still has to finish. */
export function countUnfinishedItems({ notStarted, inProgress }: ItemProgress): number {
  return notStarted + inProgress;
}

/** The number of work items by how their status counts, with the color of its icon. */
export function countByEffect({ completed, inProgress, notStarted, cancelled }: ItemProgress) {
  return [
    { effect: "completed", count: completed, color: "text-success" },
    { effect: "in_progress", count: inProgress, color: "text-theme-text" },
    { effect: "not_started", count: notStarted, color: "text-muted-foreground" },
    { effect: "cancelled", count: cancelled, color: "text-muted-foreground" },
  ] as const;
}

/** How many scales a workspace can have, and values a scale. */
export const MOST_ESTIMATION_SCALES = 50;
export const MOST_ESTIMATION_VALUES = 50;

export const BLANK_ESTIMATION_SCALE: EstimationScaleContent = {
  name: "",
  kind: "CUSTOM",
  values: [],
};

/** What the amounts of a scale of this kind count, as the API says it for an existing one. */
const UNITS: Record<EstimationKind, EstimationUnit | undefined> = {
  FIBONACCI: "POINTS",
  LINEAR: "POINTS",
  T_SHIRT: undefined,
  HOURS: "HOURS",
  DAYS: "DAYS",
  CUSTOM: undefined,
};

export function findUnit(kind: EstimationKind): EstimationUnit | undefined {
  return UNITS[kind];
}

/** Whether the values of a scale of this kind can have amounts. Those of a custom one may. */
export function canHaveAmounts(kind: EstimationKind): boolean {
  return kind !== "T_SHIRT";
}

export function startEstimationValue(): EstimationValueContent {
  return { id: startDraftId(), label: "", amount: "" };
}

export function readEstimationScaleContent({
  name,
  kind,
  values,
}: EstimationScale): EstimationScaleContent {
  return {
    name,
    kind,
    values: values.map(({ id, label, amount = "" }) => ({ id, label, amount })),
  };
}

/** The values as the API takes them for a scale of this kind. */
export function toStoredValues(
  kind: EstimationKind,
  values: readonly EstimationValueContent[],
): components["schemas"]["v1EstimationValues"] {
  return values.map((value) => ({
    id: isDraftEntry(value) ? undefined : value.id,
    label: value.label.trim(),
    // The user can have typed amounts before they chose a kind without any.
    amount: (canHaveAmounts(kind) && value.amount.trim()) || undefined,
  }));
}

/** Puts the edit of a scale on top of another state, value by value. */
export function rebaseEstimationScale(
  before: EstimationScaleContent,
  edited: EstimationScaleContent,
  stored: EstimationScaleContent,
): EstimationScaleContent {
  return {
    ...rebaseContent(before, edited, stored),
    values: rebaseEntries(before.values, edited.values, stored.values, ({ label }) => label),
  };
}

/** The estimates that work items can have, like the other choices for them. Empty without a scale. */
export function listEstimates(scale: EstimationScale | undefined): { id: string; name: string }[] {
  return (scale?.values ?? []).map(({ id, label }) => ({ id, name: label }));
}

/** Writes an amount of the API, such as "0.5", as people read numbers in this language. */
export function formatAmount(locale: Locale, amount: string): string {
  return new Intl.NumberFormat(locale, { maximumFractionDigits: 6 }).format(Number(amount));
}
