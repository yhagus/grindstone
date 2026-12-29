import type { components } from "../generated/api";
import { isRefusal } from "./api";
import {
  isSameApprovalPolicy,
  toApprovalPolicyContent,
  toApprovalPolicyDraft,
} from "./approvalPolicies";
import type { ApprovalPolicyDraft } from "./approvalPolicies";
import { findRequiredRequest } from "./approvals";
import type { ApprovalRequest } from "./approvals";
import type { TransitionEnds } from "./transitions";
import type { Workflow } from "./workflows";

/** What a work item needs before it takes a transition, as the API stores it. */
export type RequirementContent = components["schemas"]["v1TransitionRequirement"];
export type RequirementKind = RequirementContent["kind"];
export type StoredRequirement = components["schemas"]["v1TransitionRequirementView"];
/** What to do about unfinished sub-items when a work item is completed. */
export type ChildrenPolicy = Workflow["childrenPolicy"];

/** A requirement to put into words. A hidden one is about a field that the user may not view. */
export interface DescribedRequirement extends Omit<RequirementContent, "approval"> {
  isHidden?: boolean;
}

/** A requirement that the user can change. Only an approval has more to it than its subject. */
export interface EditedRequirement extends Omit<RequirementContent, "approval"> {
  approval?: ApprovalPolicyDraft;
}

/** How far the approval is that a transition requires. */
export type ApprovalState = NonNullable<
  components["schemas"]["TransitionCheckViewRequirement"]["approvalState"]
>;

/** A requirement with whether a work item meets it. */
export interface JudgedRequirement extends DescribedRequirement {
  isMet: boolean;
  /** Only for an approval, and absent for whoever may not view the work item. */
  approvalState?: ApprovalState;
}

export const STANDARD_FIELDS = [
  "description",
  "type",
  "priority",
  "estimate",
  "labels",
  "assignees",
  "primary_assignee",
  "start_date",
  "due_date",
] as const;
export type StandardField = (typeof STANDARD_FIELDS)[number];

/** How many requirements a transition can have. */
export const MOST_REQUIREMENTS = 50;

/** Names what a requirement is about. A transition asks for it only once. */
export function toRequirementSubject({ kind, key = "" }: DescribedRequirement): string {
  return `${kind}:${key}`;
}

/**
 * The key of the field that somebody has to fill in to meet the requirement. `undefined` when it is about
 * something else, or about a field that the user may not view.
 */
export function findRequiredFieldKey(requirement: DescribedRequirement): string | undefined {
  const { kind, key, isHidden } = requirement;
  if (isHidden) return undefined;
  if (kind === "review_link") return kind;
  return kind === "field" || kind === "custom_field" ? key : undefined;
}

/** What the user edits, without the IDs that the API gives. */
export function toEditedRequirements(
  requirements: readonly StoredRequirement[],
): EditedRequirement[] {
  return requirements.map(({ kind, key, name, approval }) => ({
    kind,
    key,
    name,
    approval: approval && toApprovalPolicyDraft(approval),
  }));
}

/** The requirements as the API takes them. */
export function toRequirementContents(
  requirements: readonly EditedRequirement[],
): RequirementContent[] {
  return requirements.map(({ kind, key, name, approval }) => ({
    kind,
    key,
    name,
    approval: approval && toApprovalPolicyContent(approval),
  }));
}

/** Whether something in it is hidden from the user, who then cannot save the requirements of the transition. */
export function hidesAnything({ isHidden, approval }: StoredRequirement): boolean {
  return isHidden || (approval?.materialFields.some((field) => field.isHidden) ?? false);
}

/** Whether both ask for the same. Their order says nothing. */
export function areSameRequirements(
  one: readonly EditedRequirement[],
  other: readonly EditedRequirement[],
): boolean {
  return one.length === other.length && one.every((requirement) => includes(other, requirement));
}

/** Makes the changes that lead from `before` to `edited` in `stored`. */
export function rebaseRequirements(
  before: readonly EditedRequirement[],
  edited: readonly EditedRequirement[],
  stored: readonly EditedRequirement[],
): EditedRequirement[] {
  const editedSubjects = new Set(edited.map(toRequirementSubject));
  const removedSubjects = new Set(
    before.map(toRequirementSubject).filter((subject) => !editedSubjects.has(subject)),
  );
  const added = edited.filter((requirement) => !includes(before, requirement));
  const addedSubjects = new Set(added.map(toRequirementSubject));

  const kept = stored.filter((requirement) => {
    const subject = toRequirementSubject(requirement);
    return !removedSubjects.has(subject) && !addedSubjects.has(subject);
  });
  return [...kept, ...added];
}

/**
 * What a work item still lacks, from the refusal of a change of its status. Empty for every other error.
 * Show it with `<TransitionRequirementList>`, because the texts in the refusal are in English only.
 */
export function readUnmetRequirements(error: unknown): JudgedRequirement[] {
  if (!isRefusal(error, "TRANSITION_REQUIREMENTS_UNMET")) return [];
  return error.details.flatMap(({ requirement }) =>
    requirement ? [{ ...requirement, isMet: false }] : [],
  );
}

/** How far the approval for the transition is, from the requests about the work item. */
export function readApprovalState(
  requests: readonly ApprovalRequest[],
  ends: TransitionEnds,
): ApprovalState {
  const state = findRequiredRequest(requests, ends)?.submission.state;
  if (state === "approved") return "met";
  return state === undefined || state === "withdrawn" ? "missing" : state;
}

/** The name of a custom field says nothing, because the API takes it from the field. An approval counts with its steps and fields. */
function includes(
  requirements: readonly EditedRequirement[],
  requirement: EditedRequirement,
): boolean {
  const subject = toRequirementSubject(requirement);
  return requirements.some(
    (other) =>
      toRequirementSubject(other) === subject &&
      isSameApprovalPolicy(other.approval, requirement.approval),
  );
}
