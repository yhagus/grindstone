import type { operations } from "~/generated/api";

export type PageExportFormat =
  operations["PageService_ExportPage"]["parameters"]["query"]["format"];

export type PageExportState =
  | { step: "idle" | "stopped" }
  /** The last edits are on their way, and then the API writes the file. */
  | { step: "saving" | "writing" }
  /** `share` is the part of the file that has arrived, from 0 to 1, as far as its size is known. */
  | { step: "receiving"; share?: number }
  /** The edits took too long to be saved, so the user has to decide. */
  | { step: "unsaved" }
  /** `retryAfter` is how many milliseconds the API wants to be left alone. */
  | { step: "failed"; format: PageExportFormat; error: unknown; retryAfter?: number };

interface PageExport {
  state: Readonly<Ref<PageExportState>>;
  isRunning: ComputedRef<boolean>;
  /** Whether the user has edits in this tab that a file would lack, and that are not about to be saved. */
  lacksEdits: ComputedRef<boolean>;
  /**
   * Saves the page as a file on the device and returns its name. Waits for edits on their way first, and
   * leaves out others only when `lacksEdits` said so before. Returns `undefined` when there is no file.
   */
  start(format: PageExportFormat): Promise<string | undefined>;
  stop(): void;
}

const FILE_ENDINGS: Record<PageExportFormat, string> = { markdown: ".md", pdf: ".pdf" };

/**
 * Downloads a page as a file for as long as the calling component is there. The request carries the access
 * token, so there is no address that somebody else could use.
 */
export function usePageExport(workspaceId: string, page: { id: string; name: string }): PageExport {
  const { $api } = useNuxtApp();
  const openText = useOpenPageText();
  const state = shallowRef<PageExportState>({ step: "idle" });
  let controller: AbortController | undefined;

  /** Empty for a page that is not open in this tab, for example one from the menu of the tree. */
  const unsavedText = computed(() => {
    const text = openText.value;
    return text?.pageId === page.id && text.hasUnsavedEdits ? text : undefined;
  });
  const isRunning = computed(() => ["saving", "writing", "receiving"].includes(state.value.step));
  const lacksEdits = computed(
    () =>
      unsavedText.value !== undefined &&
      (!unsavedText.value.isSaving || state.value.step === "unsaved"),
  );

  /** Returns whether all edits are saved. */
  async function saveEdits(): Promise<boolean> {
    if (!unsavedText.value) return true;
    state.value = { step: "saving" };
    await unsavedText.value.finishSaving();
    return !unsavedText.value;
  }

  async function start(format: PageExportFormat): Promise<string | undefined> {
    if (isRunning.value) return undefined;
    const isGapAccepted = lacksEdits.value;
    controller = new AbortController();
    const { signal } = controller;
    let response: Response | undefined;
    try {
      const isComplete = isGapAccepted || (await saveEdits());
      signal.throwIfAborted();
      if (!isComplete) {
        state.value = { step: "unsaved" };
        return undefined;
      }

      state.value = { step: "writing" };
      const request = $api.GET("/api/v1/workspaces/{workspaceId}/pages/{pageId}/export", {
        params: { path: { workspaceId, pageId: page.id }, query: { format } },
        parseAs: "stream",
        signal,
      });
      ({ response } = await request);
      const body = await unwrap(request);
      signal.throwIfAborted();

      state.value = { step: "receiving" };
      const file = await receiveFile(body, response.headers, (share) => {
        if (!signal.aborted) state.value = { step: "receiving", share };
      });
      signal.throwIfAborted();

      const name =
        readFileName(response.headers.get("Content-Disposition")) ??
        `${page.name}${FILE_ENDINGS[format]}`;
      saveFile(file, name);
      state.value = { step: "idle" };
      return name;
    } catch (error) {
      // Another run may have begun since this one was stopped.
      if (signal.aborted) return undefined;
      const retryAfter = response && readRetryAfter(response);
      state.value = { step: "failed", format, error, retryAfter };
      return undefined;
    }
  }

  function stop(): void {
    if (!isRunning.value) return;
    controller?.abort();
    state.value = { step: "stopped" };
  }
  onScopeDispose(stop);

  return { state, isRunning, lacksEdits, start, stop };
}
