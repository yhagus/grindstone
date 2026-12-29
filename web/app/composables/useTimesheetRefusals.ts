import { timesheetMessages } from "~/messages/timesheets";

interface TimesheetRefusals {
  /** Explains why there is no timesheet, unless the refusal is about nothing special. */
  explainReport(error: unknown): string | undefined;
  /** The same for a request about a file. */
  explainExport(error: unknown): string | undefined;
}

/** Explains in the current language why the API refused something about timesheets. */
export function useTimesheetRefusals(): TimesheetRefusals {
  const messages = useMessages(timesheetMessages);

  function explainValidation(error: unknown): string {
    const { period, timeZone, filter } = messages.value.refused;
    const fields = rejectedFields(error);
    if (fields.includes("from") || fields.includes("to")) return period;
    return fields.includes("timeZone") ? timeZone : filter;
  }

  return {
    explainReport(error) {
      if (isRefusal(error, "TIMESHEET_TOO_LARGE")) return messages.value.refused.tooLarge;
      return isRefusal(error, "VALIDATION_FAILED") ? explainValidation(error) : undefined;
    },
    explainExport(error) {
      const { refused } = messages.value;
      switch (error instanceof ApiError ? error.errorCode : undefined) {
        case "TIMESHEET_TOO_LARGE":
          return refused.tooLarge;
        case "TIMESHEET_EXPORT_LIMIT":
          return refused.tooManyWaiting;
        case "TIMESHEET_EXPORT_NOT_READY":
          return refused.notReady;
        case "TIMESHEET_EXPORT_OUTDATED":
          return refused.outdated;
        case "NOT_FOUND":
          return refused.gone;
        case "AUTH_FORBIDDEN":
          return refused.forbidden;
        case "SERVICE_UNAVAILABLE":
          return refused.storageUnavailable;
        case "VALIDATION_FAILED":
          return explainValidation(error);
        default:
          return undefined;
      }
    },
  };
}
