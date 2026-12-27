import type { components } from "../generated/api";
import { RELATIONSHIP_KINDS, toRequirementSubject } from "./transitionRequirements";
import type { DescribedRequirement, RelationshipKind } from "./transitionRequirements";
import type { WorkflowStatus } from "./workflows";

/** The decision about a transition, with everything that led to it. */
export type TransitionCheck = components["schemas"]["v1TransitionCheckView"];
/** What the API judges: a transition of a work item that exists only in the request. */
export type ProposedTransition = components["schemas"]["WorkflowServiceCheckTransitionBody"];

export interface SubItemDraft {
  id: string;
  title: string;
  statusId: string;
}

/** A work item that exists only on the page, to check a transition with. */
export interface ItemDraft {
  /** What the user entered for each field and for the review link, under the subject of its requirement. */
  values: Readonly<Record<string, string>>;
  relationships: readonly RelationshipKind[];
  children: readonly SubItemDraft[];
  isCreatedByMe: boolean;
  isAssignedToMe: boolean;
}

export const EMPTY_ITEM: ItemDraft = {
  values: {},
  relationships: [],
  children: [],
  isCreatedByMe: false,
  isAssignedToMe: false,
};

/** How many sub-items the API takes with a check. */
export const MOST_CHECKED_CHILDREN = 500;

/** Whether unfinished sub-items count, because of the policy of the workflow or of a requirement. */
export function countsChildren(
  from: WorkflowStatus,
  to: WorkflowStatus,
  requirements: readonly DescribedRequirement[],
): boolean {
  const isCompletion = to.effect === "completed" && from.effect !== "completed";
  return isCompletion || requirements.some(({ kind }) => kind === "children_finished");
}

/** The kinds of relationships that `requirements` ask for. */
export function listAskedRelationships(
  requirements: readonly DescribedRequirement[],
): RelationshipKind[] {
  const asked = requirements.filter(({ kind }) => kind === "relationship").map(({ key }) => key);
  return RELATIONSHIP_KINDS.filter((kind) => asked.includes(kind));
}

/**
 * The part of `draft` that matters for `requirements`. The user may have entered more for another
 * transition before. `children` are those to send, if any count.
 */
export function toCheckedItem(
  draft: ItemDraft,
  requirements: readonly DescribedRequirement[],
  children: ProposedTransition["item"]["children"],
): ProposedTransition["item"] {
  const reviewLink = requirements.find(({ kind }) => kind === "review_link");
  return {
    fields: collectValues(draft, requirements, "field"),
    customFields: collectValues(draft, requirements, "custom_field"),
    relationships: listAskedRelationships(requirements).filter((kind) =>
      draft.relationships.includes(kind),
    ),
    reviewLink: reviewLink && draft.values[toRequirementSubject(reviewLink)]?.trim(),
    children,
    isCreatedByMe: draft.isCreatedByMe,
    isAssignedToMe: draft.isAssignedToMe,
  };
}

/** The values of `draft` by the key of the field. A hidden field has no key, so it gets none. */
function collectValues(
  draft: ItemDraft,
  requirements: readonly DescribedRequirement[],
  kind: "field" | "custom_field",
): Record<string, string> {
  return Object.fromEntries(
    requirements.flatMap((requirement) => {
      if (requirement.kind !== kind || !requirement.key) return [];
      return [[requirement.key, draft.values[toRequirementSubject(requirement)] ?? ""]];
    }),
  );
}
