import { cycleMessages } from "~/messages/cycles";

interface CycleRefusals {
  /** Explains any refused request about cycles that concerns no single field. */
  describeCycleRefusal(error: unknown): string;
}

/** Explains in the current language why the API refused something about cycles. */
export function useCycleRefusals(): CycleRefusals {
  const messages = useMessages(cycleMessages);
  const { describeApiError } = useApiErrorMessages();

  return {
    describeCycleRefusal(error) {
      const { refused } = messages.value;
      if (rejectedFields(error).includes("itemIds")) return refused.itemsUnavailable;
      if (rejectedFields(error).includes("destinationId")) return refused.destination;
      switch (error instanceof ApiError ? error.errorCode : undefined) {
        case "CYCLE_CHANGED":
          return refused.changedMeanwhile;
        case "CYCLES_OVERLAP":
          return refused.overlap;
        case "CYCLE_ALREADY_ACTIVE":
          return refused.otherActive;
        case "CYCLE_NOT_PLANNED":
          return refused.notPlanned;
        case "CYCLE_NOT_ACTIVE":
          return refused.notActive;
        case "CYCLE_NOT_CLOSED":
          return refused.notClosed;
        case "CYCLE_ALREADY_TRANSFERRED":
          return refused.alreadyTransferred;
        case "CYCLE_CLOSED":
          return refused.closed;
        case "WORK_ITEM_IN_ACTIVE_CYCLE":
          return refused.itemsInActiveCycle;
        default:
          return describeApiError(error);
      }
    },
  };
}
