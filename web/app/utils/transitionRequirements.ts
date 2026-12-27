import type { components } from "../generated/api";
import { isRefusal } from "./api";
import type { Workflow } from "./workflows";
import { isFieldKey } from "./workspaceRoles";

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
/** How many characters the name of a custom field can have. */
const LONGEST_FIELD_NAME = 100;

/** Names what a requirement is about. A transition asks for it only once. */
export function toRequirementSubject({ kind, key = "" }: RequirementContent): string {
  return `${kind}:${key}`;
}

/** What is wrong with a custom field that the user describes, if anything. */
export function findCustomFieldProblem(key: string, name: string): "key" | "name" | undefined {
  if (!isFieldKey(key)) return "key";
  return name === "" || [...name].length > LONGEST_FIELD_NAME ? "name" : undefined;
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

function includes(
  requirements: readonly RequirementContent[],
  { kind, key, name }: RequirementContent,
): boolean {
  return requirements.some(
    (other) => other.kind === kind && other.key === key && other.name === name,
  );
}
