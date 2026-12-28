import { workItemMoveMessages } from "~/messages/workItemMoves";

interface MovePlaces {
  /** Whether the user may still move every work item out of its list, by the current state. */
  canLeave: () => boolean;
  /** Whether the user may still create work items in the chosen list. */
  canEnter: () => boolean;
}

/** Returns a function that explains why the API refused a move or its preview. */
export function useWorkItemMoveRefusals({
  canLeave,
  canEnter,
}: MovePlaces): (error: unknown) => string {
  const messages = useMessages(workItemMoveMessages);
  const { describeApiError } = useApiErrorMessages();

  /** The API does not say which right is missing. */
  function explainForbidden(): string {
    const { originForbidden, destinationForbidden, partForbidden } = messages.value.refused;
    if (!canLeave()) return originForbidden;
    return canEnter() ? partForbidden : destinationForbidden;
  }

  return (error) => {
    const { refused } = messages.value;
    if (!(error instanceof ApiError)) return describeApiError(error);
    switch (error.errorCode) {
      case "IMPACT_CHANGED":
        return refused.impactChanged;
      case "WORK_ITEM_CHANGED":
        return refused.itemChanged;
      case "MOVE_MAPPING_REQUIRED":
        return lacksHiddenField(error) ? refused.hiddenField : refused.undecided;
      case "MOVE_HIDDEN_SUB_ITEMS":
        return refused.hiddenSubItems;
      case "STATUS_EFFECT_MISMATCH":
        return refused.effectMismatch;
      case "LIST_WITHOUT_WORKFLOW":
        return refused.withoutWorkflow;
      case "PROJECT_ARCHIVED":
        return refused.archived;
      case "WORK_ITEM_ARCHIVED":
        return refused.itemArchived;
      case "AUTH_FORBIDDEN":
        return explainForbidden();
      case "NOT_FOUND":
        return refused.gone;
    }
    const rejected = rejectedFields(error);
    if (rejected.includes("listId")) return refused.sameList;
    const isReplacementGone = rejected.some(
      (field) => field.startsWith("statusReplacements") || field.startsWith("typeReplacements"),
    );
    // A value that no work item needs any more is refused as well.
    return isReplacementGone || listRefusedFieldKeys(rejected).length > 0
      ? refused.replacementGone
      : describeApiError(error);
  };
}
