import { approvalMessages } from "~/messages/approvals";
import { workItemMessages } from "~/messages/workItems";

/** An icon with its colors and words, for `<AutomationMark>`. */
interface ApprovalMark extends ApprovalLook {
  text: string;
}

interface ApprovalTexts {
  nameTransition(request: Pick<ApprovalRequest, "fromStatus" | "toStatus">): string;
  /** `undefined` stands for a deleted account. */
  namePerson(person: { name?: string } | undefined): string;
  nameRole(role: Pick<ApprovalRole, "name"> & { isHidden?: boolean }): string;
  /** Names material fields, and says how many the user may not view. Empty without any. */
  nameFields(fields: readonly NamedField[], hiddenCount?: number): string;
  describeSubmission(state: ApprovalSubmission["state"]): ApprovalMark;
  describeStep(state: ApprovalStep["state"]): ApprovalMark;
  yourTurn: ComputedRef<ApprovalMark>;
  /** Names everybody whose turn it is in the open step. Empty when nobody can decide now. */
  listAwaited(step: ApprovalStep): string;
  /** Explains why the API refused a change of an approval. */
  explainRefusal(error: unknown): string;
}

/** A field of a work item as an approval names it. Only a custom field has a name. */
interface NamedField {
  key?: string;
  name?: string;
  isHidden?: boolean;
}

/** Puts approval requests into words. */
export function useApprovalTexts(): ApprovalTexts {
  const messages = useMessages(approvalMessages);
  const itemTexts = useMessages(workItemMessages);
  const { describeApiError } = useApiErrorMessages();
  const { nameField } = useWorkItemFieldNames();

  function nameRole({ name, isHidden }: Parameters<ApprovalTexts["nameRole"]>[0]): string {
    const { holdersOf, hiddenRole, deletedRole } = messages.value.step;
    if (isHidden) return hiddenRole;
    return name === undefined ? deletedRole : holdersOf(name);
  }

  return {
    nameTransition: ({ fromStatus, toStatus }) =>
      messages.value.transition(fromStatus.name, toStatus.name),
    namePerson: (person) => person?.name ?? itemTexts.value.details.deletedUser,
    nameRole,
    nameFields(fields, hiddenCount = 0) {
      const names = fields.flatMap(({ key = "", name, isHidden }) =>
        isHidden ? [] : (name ?? nameField(key) ?? key),
      );
      const hidden = hiddenCount + fields.filter(({ isHidden }) => isHidden).length;
      return [...names, ...(hidden > 0 ? [messages.value.ending.hiddenFields(hidden)] : [])].join(
        ", ",
      );
    },
    describeSubmission(state) {
      const look = SUBMISSION_LOOKS[state] ?? UNKNOWN_APPROVAL_LOOK;
      return {
        ...look,
        text: messages.value.submissionStates[state] ?? messages.value.unknownState,
      };
    },
    describeStep(state) {
      const look = STEP_LOOKS[state] ?? UNKNOWN_APPROVAL_LOOK;
      return { ...look, text: messages.value.stepStates[state] ?? messages.value.unknownState };
    },
    yourTurn: computed(() => ({ ...YOUR_TURN_LOOK, text: messages.value.yourTurn })),
    listAwaited(step) {
      const people = listAwaitedReviewers(step).flatMap(({ name }) => name ?? []);
      // Nobody holds a role that is deleted.
      const roles = step.roles.filter(({ name, isHidden }) => isHidden || name !== undefined);
      return [...people, ...roles.map(nameRole)].join(", ");
    },
    explainRefusal(error) {
      const { refusals } = messages.value;
      if (!(error instanceof ApiError)) return describeApiError(error);
      // Whoever asks can only leave the steps out, or has to, so what the transition requires is another by now.
      if (rejectedFields(error).includes("steps")) return refusals.policyChanged;
      switch (error.errorCode) {
        case "APPROVAL_CHANGED":
          return refusals.changed;
        case "APPROVAL_OPEN":
          return refusals.alreadyOpen;
        case "APPROVAL_STEP_NOT_OPEN":
          return refusals.stepNotOpen;
        case "APPROVAL_ALREADY_DECIDED":
          return refusals.alreadyDecided;
        case "STATUS_CHANGED":
          return refusals.statusChanged;
        case "APPROVAL_OUT_OF_REACH":
          return refusals.outOfReach;
        case "APPROVAL_ALREADY_MET":
          return refusals.alreadyMet;
        case "AUTH_FORBIDDEN":
          return refusals.forbidden;
        default:
          return describeApiError(error);
      }
    },
  };
}
