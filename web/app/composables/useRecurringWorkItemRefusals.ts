import { recurringWorkItemMessages } from "~/messages/recurringWorkItems";

interface RecurringWorkItemRefusals {
  /** Explains any refused request about a schedule that concerns no single field of the form. */
  describeRefusal(error: unknown): string;
  /** Explains why a schedule could not be paused, resumed or deleted, where there is no form. */
  describeActionRefusal(error: unknown): string;
  /** Explains why a failed date could not be tried again. */
  describeRetryRefusal(error: unknown): string;
}

/** Explains in the current language why the API refused something about a schedule. */
export function useRecurringWorkItemRefusals(): RecurringWorkItemRefusals {
  const messages = useMessages(recurringWorkItemMessages);
  const { describeApiError } = useApiErrorMessages();

  function describeRefusal(error: unknown): string {
    const { refused } = messages.value;
    switch (error instanceof ApiError ? error.errorCode : undefined) {
      case "RECURRING_WORK_ITEM_CHANGED":
        return refused.changedMeanwhile;
      case "LIST_WITHOUT_WORKFLOW":
        return refused.withoutWorkflow;
      case "AUTH_FORBIDDEN":
        return refused.forbidden;
      case "NOT_FOUND":
        return refused.gone;
      default:
        return describeApiError(error);
    }
  }

  return {
    describeRefusal,
    describeActionRefusal(error) {
      const { refused } = messages.value;
      if (isRefusal(error, "RECURRING_WORK_ITEM_CHANGED")) return refused.actionOutdated;
      if (refusesValues(error)) return refused.resumeValues;
      if (rejectedFields(error).includes("endDate")) return refused.resumeOver;
      return describeRefusal(error);
    },
    describeRetryRefusal(error) {
      const { occurrences, notPermitted } = messages.value;
      switch (error instanceof ApiError ? error.errorCode : undefined) {
        case "RECURRING_WORK_ITEM_PAUSED":
          return occurrences.refused.paused;
        case "RECURRING_WORK_ITEM_CHANGED":
          return occurrences.refused.changedMeanwhile;
        case "AUTH_FORBIDDEN":
          return notPermitted;
        default:
          return describeRefusal(error);
      }
    },
  };
}
