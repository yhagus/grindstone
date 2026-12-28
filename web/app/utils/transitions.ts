import type { components } from "../generated/api";
import type { Workflow, WorkflowStatus } from "./workflows";
import type { GrantCondition } from "./workspaceRoles";

/** One direction between two statuses. The way back is a transition of its own. */
export type WorkflowTransition = Workflow["transitions"][number];
/** The roles of a workspace, and which of them have which transitions of one workflow. */
export type TransitionGrants = components["schemas"]["v1TransitionGrantsView"];
/** Replaces the conditions under which one role has one transition. */
export type TransitionGrantChange =
  components["schemas"]["WorkflowServiceUpdateTransitionGrantsBody"]["changes"][number];

/** The two ends of a transition that the user chooses. Empty while nothing is chosen. */
export interface TransitionEnds {
  fromStatusId: string;
  toStatusId: string;
}

/** What the matrix of grants is narrowed to. Empty for everything. */
export interface TransitionFilter extends TransitionEnds {
  roleId: string;
}

export interface NamedTransition<Transition extends WorkflowTransition = WorkflowTransition> {
  id: string;
  /** The names of its statuses, such as "Pending → Ready to Test". */
  name: string;
  from: WorkflowStatus;
  to: WorkflowStatus;
  /** As the API gave it. */
  transition: Transition;
}

/** How many transitions a workflow can have. */
export const MOST_TRANSITIONS = 1000;

/** How many changes of grants the API takes at once. */
export const MOST_GRANT_CHANGES = 500;

const EVERY_CONDITION: readonly GrantCondition[] = ["ALL", "CREATED_BY_ME", "ASSIGNED_TO_ME"];

/** The transitions of a workflow in the order of its statuses, first by where they start. */
export function listTransitions<Transition extends WorkflowTransition>(workflow: {
  statuses: readonly WorkflowStatus[];
  transitions: readonly Transition[];
}): NamedTransition<Transition>[] {
  const places = new Map(workflow.statuses.map(({ id }, place) => [id, place]));
  const placeOf = (status: WorkflowStatus): number => places.get(status.id) ?? 0;

  return workflow.transitions
    .flatMap((transition) => {
      const from = workflow.statuses[places.get(transition.fromStatusId) ?? -1];
      const to = workflow.statuses[places.get(transition.toStatusId) ?? -1];
      if (!from || !to) return [];
      return [{ id: transition.id, name: `${from.name} → ${to.name}`, from, to, transition }];
    })
    .toSorted(
      (one, other) =>
        placeOf(one.from) - placeOf(other.from) || placeOf(one.to) - placeOf(other.to),
    );
}

/** The transition between two statuses, if the workflow has it. */
export function findTransition(
  { transitions }: Pick<Workflow, "transitions">,
  { fromStatusId, toStatusId }: TransitionEnds,
): WorkflowTransition | undefined {
  return transitions.find(
    (transition) =>
      transition.fromStatusId === fromStatusId && transition.toStatusId === toStatusId,
  );
}

/** How a grant names the transition. */
export function toTransitionTarget({ fromStatusId, toStatusId }: TransitionEnds): string {
  return `${fromStatusId}:${toStatusId}`;
}

/** A role that has a transition, with its conditions for it. */
export interface TransitionRole {
  id: string;
  name: string;
  conditions: GrantCondition[];
}

/** The roles that have each transition, by name, under the ID of the transition. */
export function groupRolesByTransition({
  roles,
  grants,
}: TransitionGrants): Map<string, TransitionRole[]> {
  const grantsOfRoles = Map.groupBy(grants, ({ roleId }) => roleId);
  const granted = roles.flatMap(({ id, name }) =>
    (grantsOfRoles.get(id) ?? []).map(({ transitionId, conditions }) => ({
      transitionId,
      role: { id, name, conditions },
    })),
  );
  const groups = Map.groupBy(granted, ({ transitionId }) => transitionId);
  return new Map([...groups].map(([id, entries]) => [id, entries.map(({ role }) => role)]));
}

/**
 * The conditions of a role for one transition as a single value, for a drop-down list. Empty when the role
 * does not have the transition. The order of `conditions` makes no difference.
 */
export function toConditionChoice(conditions: readonly GrantCondition[]): string {
  return EVERY_CONDITION.filter((condition) => conditions.includes(condition)).join(",");
}

/** The reverse of `toConditionChoice()`. */
export function readConditionChoice(choice: string): GrantCondition[] {
  const chosen = choice.split(",");
  return EVERY_CONDITION.filter((condition) => chosen.includes(condition));
}

/** What users choose from. "ALL" covers the other conditions, so it stands alone. */
export const CONDITION_CHOICES: readonly string[] = [
  toConditionChoice(["ALL"]),
  toConditionChoice(["CREATED_BY_ME"]),
  toConditionChoice(["ASSIGNED_TO_ME"]),
  toConditionChoice(["CREATED_BY_ME", "ASSIGNED_TO_ME"]),
];
