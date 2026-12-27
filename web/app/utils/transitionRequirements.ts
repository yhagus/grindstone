import type { components } from "../generated/api";
import { isRefusal } from "./api";
import type { Workflow } from "./workflows";

/** What a work item needs before it takes a transition, as the API stores it. */
export type RequirementContent = components["schemas"]["v1TransitionRequirement"];
export type RequirementKind = RequirementContent["kind"];
/** What to do about unfinished sub-items when a work item is completed. */
export type ChildrenPolicy = Workflow["childrenPolicy"];

/** A requirement to put into words. A hidden one is about a field that the user may not view. */
export interface DescribedRequirement extends RequirementContent {
  isHidden?: boolean;
}

/** A requirement with whether a work item meets it. */
export interface JudgedRequirement extends DescribedRequirement {
  isMet: boolean;
}

export const STANDARD_FIELDS = [
  "description",
  "type",
  "priority",
  "labels",
  "assignees",
  "primary_assignee",
  "start_date",
  "due_date",
] as const;
export type StandardField = (typeof STANDARD_FIELDS)[number];

export const RELATIONSHIP_KINDS = [
  "blocks",
  "blocked_by",
  "relates_to",
  "duplicates",
  "duplicated_by",
  "depends_on",
  "required_by",
] as const;
export type RelationshipKind = (typeof RELATIONSHIP_KINDS)[number];

/** How many requirements a transition can have. */
export const MOST_REQUIREMENTS = 50;

/** Names what a requirement is about. A transition asks for it only once. */
export function toRequirementSubject({ kind, key = "" }: RequirementContent): string {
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

/** The requirements as the API takes them, without the IDs that it gives. */
export function toRequirementContents(
  requirements: readonly DescribedRequirement[],
): RequirementContent[] {
  return requirements.map(({ kind, key, name }) => ({ kind, key, name }));
}

/** Whether both ask for the same. Their order says nothing. */
export function areSameRequirements(
  one: readonly RequirementContent[],
  other: readonly RequirementContent[],
): boolean {
  return one.length === other.length && one.every((requirement) => includes(other, requirement));
}

/** Makes the changes that lead from `before` to `edited` in `stored`. */
export function rebaseRequirements(
  before: readonly RequirementContent[],
  edited: readonly RequirementContent[],
  stored: readonly RequirementContent[],
): RequirementContent[] {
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

/** The name of a custom field says nothing, because the API takes it from the field. */
function includes(
  requirements: readonly RequirementContent[],
  requirement: RequirementContent,
): boolean {
  const subject = toRequirementSubject(requirement);
  return requirements.some((other) => toRequirementSubject(other) === subject);
}
