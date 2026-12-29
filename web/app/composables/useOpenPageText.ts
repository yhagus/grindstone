/** What the frame around an open page has to know about the edits of the user there. */
export interface OpenPageText {
  pageId: string;
  hasUnsavedEdits: boolean;
  /** Whether the unsaved edits are on their way, so that they are likely to be saved in a moment. */
  isSaving: boolean;
  /** Waits a moment for edits that are on their way. */
  finishSaving(): Promise<void>;
}

/** The text that is open in this tab. `undefined` on every other page. */
export function useOpenPageText(): ComputedRef<OpenPageText | undefined> {
  const announced = announcedState();
  return computed(() => announced.value?.());
}

/** Tells the frame about the text for as long as the calling component is there. */
export function announcePageText(readText: () => OpenPageText): void {
  const announced = announcedState();
  announced.value = readText;
  onScopeDispose(() => {
    // The next page may have announced its own already.
    if (announced.value === readText) announced.value = undefined;
  });
}

function announcedState(): Ref<(() => OpenPageText) | undefined> {
  return useState<(() => OpenPageText) | undefined>("open-page-text", () => undefined);
}
