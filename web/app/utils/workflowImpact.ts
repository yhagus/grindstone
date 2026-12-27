import type { components } from "../generated/api";
import { isRefusal, rejectedFields } from "./api";
import type { WorkflowStatus } from "./workflows";

/**
 * What the retirement of statuses, or another workflow for a project or list, touches. What the user may not
 * see and what is in the Trash is only counted.
 */
export type WorkflowImpact = components["schemas"]["v1WorkflowImpact"];
/** A status that goes, with the number of work items in it. */
export type ImpactedStatus = WorkflowImpact["statuses"][number];
export type StatusReplacement = components["schemas"]["v1StatusReplacement"];
/** One status of a retirement. */
export type RetiredStatus = components["schemas"]["v1RetireStatusesRequestStatus"];

/**
 * The replacement that the user chose for each status, under the ID of the status. A choice can have become
 * impossible, so read it with `readReplacement()`.
 */
export type ReplacementChoices = Readonly<Record<string, string>>;

interface ImpactedTransition {
  id: string;
  /** The names of its statuses, such as "Pending → Ready to Test". */
  name: string;
  /** The names of the roles that lose it. */
  roles: string[];
}

/** The statuses whose work items need a replacement. */
export function listOccupiedStatuses({ statuses }: WorkflowImpact): ImpactedStatus[] {
  return statuses.filter(({ items }) => items > 0);
}

/**
 * The `offered` statuses to which the user may move the work items in `status`. Without `workflow.manage`,
 * these are only the ones that reports count in the same way, so that nobody completes work around the
 * transitions. The API decides that.
 */
export function listPermittedReplacements(
  status: ImpactedStatus,
  offered: readonly WorkflowStatus[],
): WorkflowStatus[] {
  return offered.filter(({ id }) => status.replacementIds.includes(id));
}

/** The chosen replacement for a status as long as the user may choose it, otherwise empty. */
export function readReplacement(
  choices: ReplacementChoices,
  offered: readonly WorkflowStatus[],
  status: ImpactedStatus,
): string {
  const chosenId = choices[status.statusId];
  return listPermittedReplacements(status, offered).find(({ id }) => id === chosenId)?.id ?? "";
}

/** The replacements to send: the possible choices for statuses that work items are in. */
export function listReplacements(
  impact: WorkflowImpact,
  offered: readonly WorkflowStatus[],
  choices: ReplacementChoices,
): StatusReplacement[] {
  return listOccupiedStatuses(impact)
    .map((status) => ({
      statusId: status.statusId,
      replacementId: readReplacement(choices, offered, status),
    }))
    .filter(({ replacementId }) => replacementId !== "");
}

/** Whether every status with work items has a replacement. */
export function hasEveryReplacement(
  impact: WorkflowImpact,
  offered: readonly WorkflowStatus[],
  choices: ReplacementChoices,
): boolean {
  return listReplacements(impact, offered, choices).length === listOccupiedStatuses(impact).length;
}

/** Whether any list gets other statuses, also one that is only counted. */
export function touchesLists({ lists, hiddenLists }: WorkflowImpact): boolean {
  return lists.length + hiddenLists > 0;
}

/** The transitions that end. `staying` names the statuses at their other end that do not go. */
export function nameImpactedTransitions(
  { statuses, transitions }: WorkflowImpact,
  staying: readonly WorkflowStatus[],
): ImpactedTransition[] {
  const names = new Map([
    ...staying.map(({ id, name }): [string, string] => [id, name]),
    ...statuses.map(({ statusId, name }): [string, string] => [statusId, name]),
  ]);
  return transitions.map(({ id, fromStatusId, toStatusId, roles }) => ({
    id,
    name: `${names.get(fromStatusId) ?? "?"} → ${names.get(toStatusId) ?? "?"}`,
    roles,
  }));
}

/** Whether the API refused a change because its impact or replacements no longer fit. */
export function isImpactRefusal(error: unknown): boolean {
  return (
    isRefusal(error, "IMPACT_CHANGED") ||
    isRefusal(error, "STATUS_REPLACEMENT_REQUIRED") ||
    isRefusal(error, "STATUS_EFFECT_MISMATCH") ||
    isReplacementRejected(error)
  );
}

/** Whether a chosen replacement, or a status that should go, is no longer there. */
export function isReplacementRejected(error: unknown): boolean {
  return rejectedFields(error).some(
    (field) => field.startsWith("statusReplacements") || field.startsWith("statuses"),
  );
}
