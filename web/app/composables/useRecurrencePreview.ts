import { watchDebounced } from "@vueuse/core";

/** How long the input has to rest, so that typing a number does not ask for each digit. */
const PREVIEW_PAUSE_MS = 400;

interface RecurrencePreview {
  dates: readonly RecurringDate[];
  /** The one in which `dates` are written, while the form can already have another. */
  timeZone: string;
}

interface LoadedRecurrencePreview {
  /** It stays while the next one is loaded. `undefined` without any. */
  preview: Readonly<ShallowRef<RecurrencePreview | undefined>>;
  /** Why there are no dates. The API refuses what it would not save either. */
  failure: Readonly<ShallowRef<unknown>>;
  reload(): Promise<void>;
}

/** The next dates of the schedule that `readContent` gives, whenever its input rests. */
export function useRecurrencePreview(
  workspaceId: string,
  readContent: () => RecurringWorkItemContent,
): LoadedRecurrencePreview {
  const requests = useRecurringWorkItemRequests(workspaceId);
  const { preview, failure, load, clear } = useImpactPreview(
    async (): Promise<RecurrencePreview> => {
      const request = toPreviewRequest(readContent());
      const { dates } = await requests.preview(request);
      return { dates, timeZone: request.timeZone };
    },
  );

  async function reload(): Promise<void> {
    // The API needs a list, because a schedule depends on what the user may do there.
    if (readContent().listId) await load();
    else clear();
  }

  // The name and the values of the work items make no difference to the dates.
  watchDebounced(() => JSON.stringify(toPreviewRequest(readContent())), reload, {
    debounce: PREVIEW_PAUSE_MS,
  });
  onMounted(reload);

  return { preview, failure, reload };
}
