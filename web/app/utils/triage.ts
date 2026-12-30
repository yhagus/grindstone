import {
  CircleCheckBig,
  CircleDot,
  CircleHelp,
  CircleX,
  Clock,
  Copy,
  Inbox,
} from "@lucide/vue";
import type { Component } from "vue";

import type { components } from "../generated/api";
import type { IntakeRequest } from "./intake";

/** A stage of the review of intake requests, as the workspace names it. There is one of each kind. */
export type TriageStatus = components["schemas"]["v1TriageStatusView"];
/** What a status means, whatever its name says. */
export type TriageKind = TriageStatus["kind"];
/** What users edit of a status. */
export type TriageStatusContent = Pick<TriageStatus, "name" | "color">;
/** The status of a request, with its name at the moment. */
export type RequestStatus = IntakeRequest["status"];

export type IntakeDecision = components["schemas"]["IntakeReviewServiceTriageIntakeRequestBody"];
/** The status that a decision gives. Accepting a request is a request of its own. */
export type DecidedKind = IntakeDecision["status"];
export type IntakeAcceptanceValues = Omit<
  components["schemas"]["IntakeReviewServiceAcceptIntakeRequestBody"],
  "updatedAt"
>;
export type AcceptedIntake = components["schemas"]["v1AcceptIntakeRequestResponse"];

export type IntakeMessage = components["schemas"]["v1IntakeMessageView"];
export type IntakeHistoryEntry = components["schemas"]["v1IntakeHistoryEntry"];

/** Tells the kinds apart beside their names, because the workspace chooses the colors. */
export const TRIAGE_ICONS: Record<TriageKind, Component> = {
  submitted: Inbox,
  under_review: CircleDot,
  needs_information: CircleHelp,
  snoozed: Clock,
  duplicate: Copy,
  rejected: CircleX,
  accepted: CircleCheckBig,
};

/** The kinds of the requests about which somebody has to decide now. */
export const OPEN_TRIAGE_KINDS: readonly TriageKind[] = [
  "submitted",
  "under_review",
  "needs_information",
];

const TRIAGE_KINDS: readonly TriageKind[] = [
  ...OPEN_TRIAGE_KINDS,
  "snoozed",
  "duplicate",
  "rejected",
  "accepted",
];

export function isTriageKind(text: unknown): text is TriageKind {
  return TRIAGE_KINDS.some((kind) => kind === text);
}

/** The most characters that the API takes for a message or a reason. */
export const MOST_INTAKE_MESSAGE_CHARACTERS = 20_000;
