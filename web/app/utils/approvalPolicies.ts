import type { components } from "../generated/api";
import {
  isSameApproval,
  readApprovalStepProblems,
  startApprovalStep,
  toApprovalStepDefinitions,
  toApprovalStepDrafts,
} from "./approvals";
import type { ApprovalStepDraft, ApprovalStepProblem } from "./approvals";
import { isSame } from "./storedValue";
import { findTransition } from "./transitions";
import type { TransitionEnds } from "./transitions";
import type { Workflow } from "./workflows";
import { WORK_ITEM_FIELD_KEYS } from "./workItemFieldKeys";

/** The approval that a transition requires, as far as the user may read it. */
export type ApprovalPolicy = components["schemas"]["v1ApprovalPolicyView"];
type ApprovalPolicyContent = components["schemas"]["v1ApprovalPolicy"];

/** The standard fields whose change can end an approval, by the keys that the API gives them. */
export const MATERIAL_FIELDS: readonly string[] = Object.values(WORK_ITEM_FIELD_KEYS);

/** A policy while somebody writes it. */
export interface ApprovalPolicyDraft {
  steps: readonly ApprovalStepDraft[];
  /** The keys of the material standard fields. */
  fields: readonly string[];
  /** The keys of the material custom fields. */
  customFields: readonly string[];
}

export function startApprovalPolicy(): ApprovalPolicyDraft {
  return { steps: [startApprovalStep()], fields: [], customFields: [] };
}

export function toApprovalPolicyDraft({
  steps,
  materialFields,
}: ApprovalPolicy): ApprovalPolicyDraft {
  const listKeys = (kind: "field" | "custom_field"): string[] =>
    materialFields.flatMap((field) => (field.kind === kind && field.key ? field.key : []));
  return {
    steps: toApprovalStepDrafts(steps),
    fields: listKeys("field"),
    customFields: listKeys("custom_field"),
  };
}

export function toApprovalPolicyContent({
  steps,
  fields,
  customFields,
}: ApprovalPolicyDraft): ApprovalPolicyContent {
  return {
    steps: toApprovalStepDefinitions(steps),
    materialFields: [
      ...fields.map((key) => ({ kind: "field" as const, key })),
      ...customFields.map((key) => ({ kind: "custom_field" as const, key })),
    ],
  };
}

/** Whether both ask the same. The order of reviewers and fields says nothing, for the API too. */
export function isSameApprovalPolicy(
  one: ApprovalPolicyDraft | undefined,
  other: ApprovalPolicyDraft | undefined,
): boolean {
  if (!one || !other) return one === other;
  return (
    isSameApproval(one.steps, other.steps) &&
    isSame(one.fields.toSorted(), other.fields.toSorted()) &&
    isSame(one.customFields.toSorted(), other.customFields.toSorted())
  );
}

/** Reads the fields of a refused policy, such as `requirements.2.approval.steps.0.userIds.1`. */
export function readPolicyStepProblems(fields: readonly string[]): ApprovalStepProblem[] {
  return readApprovalStepProblems(
    fields.map((field) => field.replace(/^requirements\.\d+\.approval\./, "")),
  );
}

/** The approval that the transition requires, if it requires one. */
export function findApprovalPolicy(
  workflow: Pick<Workflow, "transitions"> | undefined,
  ends: TransitionEnds,
): ApprovalPolicy | undefined {
  const requirements = workflow && findTransition(workflow, ends)?.requirements;
  return requirements?.find(({ kind }) => kind === "approval")?.approval;
}

/** The keys of the material fields that the user may view. */
export function listMaterialKeys(policy: ApprovalPolicy | undefined): string[] {
  return policy?.materialFields.flatMap(({ key, isHidden }) => (isHidden || !key ? [] : key)) ?? [];
}
