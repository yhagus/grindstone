import { workItemCreationMessages } from "~/messages/workItemCreation";

/** Returns what explains why the API did not save a draft. */
export function useDraftRefusals(): (error: unknown) => string {
  const messages = useMessages(workItemCreationMessages);
  const { describeApiError } = useApiErrorMessages();

  return (error) => {
    const { changed, gone, refused } = messages.value.draft;
    if (isRefusal(error, "WORK_ITEM_DRAFT_CHANGED")) return changed;
    if (isRefusal(error, "NOT_FOUND")) return gone;
    // There can be too many drafts, or one of them has too much in it.
    if (isRefusal(error, "VALIDATION_FAILED")) return refused;
    return describeApiError(error);
  };
}
