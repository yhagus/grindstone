import { timeTrackingMessages } from "~/messages/timeTracking";

interface TimeEntryRefusals {
  /** Explains why a change of an entry or a timer was refused, unless the refusal is about nothing special. */
  explainTimeRefusal(error: unknown): string | undefined;
}

/** Explains in the current language why the API refused something about time on a work item. */
export function useTimeEntryRefusals(): TimeEntryRefusals {
  const messages = useMessages(timeTrackingMessages);

  return {
    explainTimeRefusal(error) {
      const { refused } = messages.value;
      switch (error instanceof ApiError ? error.errorCode : undefined) {
        case "TIME_ENTRY_CHANGED":
          return refused.changedMeanwhile;
        case "TIME_TRACKING_DISABLED":
          return refused.disabled;
        case "TIMER_ALREADY_OPEN":
          return refused.alreadyOpen;
        case "TIMER_ALREADY_RUNNING":
          return refused.alreadyRunning;
        case "TIMER_NOT_RUNNING":
          return refused.notRunning;
        case "TIMER_NOT_PAUSED":
          return refused.notPaused;
        case "TIMER_NOT_STOPPED":
          return refused.notStopped;
        case "NOT_FOUND":
          return refused.gone;
        case "AUTH_FORBIDDEN":
          return refused.forbidden;
        case "VALIDATION_FAILED":
          return rejectedFields(error).includes("description")
            ? messages.value.form.descriptionTooLong
            : undefined;
        default:
          return undefined;
      }
    },
  };
}
