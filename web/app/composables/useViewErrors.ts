import { workItemViewMessages } from "~/messages/workItemViews";

interface ViewErrors {
  /** Explains why a request about a saved view failed. */
  describeViewError(error: unknown): string;
  /** What to say beside the field for `name`, or `undefined` when the API did not refuse that. */
  describeNameError(error: unknown, name: string): string | undefined;
}

export function useViewErrors(): ViewErrors {
  const messages = useMessages(workItemViewMessages);
  const { describeApiError } = useApiErrorMessages();

  return {
    describeViewError(error) {
      const { refusals } = messages.value;
      if (isRefusal(error, "SAVED_VIEW_CHANGED")) return refusals.changed;
      if (isRefusal(error, "AUTH_FORBIDDEN")) return refusals.forbidden;
      const fields = rejectedFields(error);
      if (fields.includes("visibility")) return refusals.ownerless;
      if (fields.includes("name")) return refusals.full;
      if (fields.some((field) => field.startsWith("definition"))) return refusals.definition;
      return describeApiError(error);
    },
    describeNameError(error, name) {
      if (!rejectedFields(error).includes("name")) return undefined;
      // The API names the same field when a place has no room for one more view.
      const isValid = name !== "" && [...name].length <= LONGEST_VIEW_NAME;
      return isValid ? undefined : messages.value.refusals.name;
    },
  };
}
