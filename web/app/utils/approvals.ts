import {
  CircleCheck,
  CircleDashed,
  CircleHelp,
  CircleMinus,
  CircleX,
  Clock,
  Undo2,
  UserRoundCheck,
} from "@lucide/vue";
import type { Component } from "vue";

import type { components } from "../generated/api";
import { isSame } from "./storedValue";
import type { TransitionEnds } from "./transitions";

/** Asks reviewers whether a work item may take a transition, with the latest of its submissions. */
export type ApprovalRequest = components["schemas"]["v1ApprovalRequestView"];
/** One round of a review. */
export type ApprovalSubmission = components["schemas"]["v1ApprovalSubmission"];
export type ApprovalStep = ApprovalSubmission["steps"][number];
export type ApprovalReviewer = ApprovalStep["reviewers"][number];
export type ApprovalRole = ApprovalStep["roles"][number];
export type ApprovalDecision = ApprovalStep["decisions"][number];
export type ApprovalStepDefinition = components["schemas"]["v1ApprovalStepDefinition"];
/** What ended a submission without its reviewers. */
export type ApprovalInvalidation = NonNullable<ApprovalSubmission["invalidation"]>;

/** Who reviews in a step and how many of them have to approve, in a submission as in the policy of a transition. */
export interface ApprovalPanel {
  threshold: number;
  reviewers: readonly { id: string; name?: string }[];
  roles: readonly { id: string; name?: string }[];
}

/** What a reviewer decides. Only a rejection has a reason, and it needs one. */
export type ApprovalVerdict = { decision: "approved" } | { decision: "rejected"; reason: string };

/** The step that waits for the user, in the submission that they see. */
export interface ApprovalTurn {
  submission: number;
  /** From 0. */
  step: number;
}

/** What a user did with a request. */
export type ApprovalOutcome =
  | ApprovalVerdict["decision"]
  | "requested"
  | "resubmitted"
  | "withdrawn";

/** The limits of the API. */
export const MOST_APPROVAL_STEPS = 10;
export const MOST_REASON_CHARACTERS = 2000;
const MOST_APPROVALS = 100;

/** How a state looks, beside its text. */
export interface ApprovalLook {
  icon: Component;
  colors: string;
}

const NEUTRAL = "bg-secondary text-foreground";
const IN_PROGRESS = "bg-theme-subtle text-theme-text";
const POSITIVE = "bg-success-subtle text-success";
const NEGATIVE = "bg-danger-subtle text-destructive";

export const SUBMISSION_LOOKS: Record<ApprovalSubmission["state"], ApprovalLook> = {
  pending: { icon: Clock, colors: IN_PROGRESS },
  approved: { icon: CircleCheck, colors: POSITIVE },
  rejected: { icon: CircleX, colors: NEGATIVE },
  withdrawn: { icon: Undo2, colors: NEUTRAL },
  invalidated: { icon: CircleMinus, colors: NEGATIVE },
};

export const STEP_LOOKS: Record<ApprovalStep["state"], ApprovalLook> = {
  waiting: { icon: CircleDashed, colors: NEUTRAL },
  open: SUBMISSION_LOOKS.pending,
  approved: SUBMISSION_LOOKS.approved,
  rejected: SUBMISSION_LOOKS.rejected,
  closed: { icon: CircleMinus, colors: NEUTRAL },
};

export const YOUR_TURN_LOOK: ApprovalLook = { icon: UserRoundCheck, colors: IN_PROGRESS };

/** The API can be newer than this build. */
export const UNKNOWN_APPROVAL_LOOK: ApprovalLook = { icon: CircleHelp, colors: NEUTRAL };

/** The step that the reviewers decide about now. -1 once the submission is over. */
export function findOpenStep(submission: ApprovalSubmission): number {
  return submission.steps.findIndex(({ state }) => state === "open");
}

/** `undefined` while the user has nothing to decide. */
export function findApprovalTurn(request: ApprovalRequest): ApprovalTurn | undefined {
  if (!request.canDecide) return undefined;
  return { submission: request.submission.number, step: findOpenStep(request.submission) };
}

/** How many approvals the step still needs. */
export function countMissingApprovals({ threshold, decisions }: ApprovalStep): number {
  const given = decisions.filter(({ decision }) => decision === "approved").length;
  return Math.max(0, threshold - given);
}

/** The named reviewers who can still decide in the step. */
export function listAwaitedReviewers({ reviewers, decisions }: ApprovalStep): ApprovalReviewer[] {
  const decided = new Set(decisions.map(({ reviewer }) => reviewer?.id));
  return reviewers.filter(({ id, isEligible }) => isEligible && !decided.has(id));
}

/** The rejection that ended the submission, if one did. */
export function findRejection({ steps }: ApprovalSubmission): ApprovalDecision | undefined {
  return steps
    .flatMap(({ decisions }) => decisions)
    .find(({ decision }) => decision === "rejected");
}

/**
 * The latest request that says how far the approval is that a transition requires, as the API judges it. One that
 * was withdrawn or used up says nothing about the next move.
 */
export function findRequiredRequest(
  requests: readonly ApprovalRequest[],
  { fromStatusId, toStatusId }: TransitionEnds,
): ApprovalRequest | undefined {
  const standing = requests.filter(
    ({ fromStatus, toStatus, submission: { isRequired, state, usedAt } }) =>
      fromStatus.id === fromStatusId &&
      toStatus.id === toStatusId &&
      isRequired &&
      state !== "withdrawn" &&
      !usedAt,
  );
  const [latest] = standing.toSorted(
    (one, other) => readSubmissionTime(other) - readSubmissionTime(one),
  );
  return (
    standing.find(({ submission }) => submission.state === "approved") ??
    standing.find(({ submission }) => submission.state === "pending") ??
    latest
  );
}

function readSubmissionTime({ submission }: ApprovalRequest): number {
  return Date.parse(submission.submittedAt);
}

/** The people and roles that steps can name. */
export interface ApprovalOffer {
  people: readonly { id: string; name: string; email: string }[];
  /** `peopleCount` is how many could decide because of the role, where that is known. */
  roles: readonly { id: string; name: string; peopleCount?: number }[];
}

/** Names for reviewers that may no longer be on offer. One without a name is deleted. */
export interface KnownReviewers {
  people: readonly { id: string; name?: string }[];
  roles: readonly { id: string; name?: string }[];
}

export function listKnownReviewers(steps: readonly ApprovalPanel[]): KnownReviewers {
  return {
    people: steps.flatMap(({ reviewers }) => reviewers),
    roles: steps.flatMap(({ roles }) => roles),
  };
}

/** A step while somebody writes it. Every edit makes a new object with the same ID. */
export interface ApprovalStepDraft {
  id: string;
  userIds: readonly string[];
  roleIds: readonly string[];
  /** As the user typed it. */
  threshold: string;
}

let draftCount = 0;

export function startApprovalStep(content: Partial<ApprovalStepDraft> = {}): ApprovalStepDraft {
  draftCount += 1;
  return {
    userIds: [],
    roleIds: [],
    threshold: "1",
    ...content,
    id: `approval-step-${draftCount}`,
  };
}

/** Drafts that begin with the steps of a former submission or of a policy. */
export function toApprovalStepDrafts(steps: readonly ApprovalPanel[]): ApprovalStepDraft[] {
  return steps.map(({ reviewers, roles, threshold }) =>
    startApprovalStep({
      userIds: reviewers.map(({ id }) => id),
      roleIds: roles.map(({ id }) => id),
      threshold: String(threshold),
    }),
  );
}

export function toApprovalStepDefinitions(
  drafts: readonly ApprovalStepDraft[],
): ApprovalStepDefinition[] {
  return drafts.map(({ userIds, roleIds, threshold }) => ({
    threshold: Number(threshold),
    userIds: [...userIds],
    roleIds: [...roleIds],
  }));
}

/** Whether both ask the same, in the same order. */
export function isSameApproval(
  one: readonly ApprovalStepDraft[],
  other: readonly ApprovalStepDraft[],
): boolean {
  const readContent = (drafts: readonly ApprovalStepDraft[]): string[][] =>
    drafts.map(({ userIds, roleIds, threshold }) => [
      threshold.trim(),
      ...userIds.toSorted(),
      ...roleIds.toSorted(),
    ]);
  return isSame(readContent(one), readContent(other));
}

/** What is wrong with the step at `index`: it names nobody, or something in one of its parts. */
export interface ApprovalStepProblem {
  index: number;
  part: "reviewers" | "userIds" | "roleIds" | "threshold";
}

export function isApprovalThreshold(text: string): boolean {
  const threshold = Number(text);
  return Number.isInteger(threshold) && threshold >= 1 && threshold <= MOST_APPROVALS;
}

/** What has to be filled in before the API can judge the steps. */
export function findIncompleteSteps(steps: readonly ApprovalStepDraft[]): ApprovalStepProblem[] {
  return steps.flatMap(({ userIds, roleIds, threshold }, index) => {
    const problems: ApprovalStepProblem[] = [];
    if (userIds.length + roleIds.length === 0) problems.push({ index, part: "reviewers" });
    if (!isApprovalThreshold(threshold)) problems.push({ index, part: "threshold" });
    return problems;
  });
}

/** Reads the fields that the API refused, such as `steps.0.userIds.1`. Others are left out. */
export function readApprovalStepProblems(fields: readonly string[]): ApprovalStepProblem[] {
  return fields.flatMap((field) => {
    const [list, position, part] = field.split(".");
    const index = Number(position);
    if (list !== "steps" || !Number.isInteger(index)) return [];
    if (part === "userIds" || part === "roleIds" || part === "threshold") return { index, part };
    return { index, part: "reviewers" };
  });
}
