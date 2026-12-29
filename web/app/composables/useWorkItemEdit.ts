export interface WorkItemEdit {
  /** What the controls show. */
  content: Readonly<Ref<WorkItemEdits>>;
  /** What is saved. */
  stored: ComputedRef<WorkItemEdits>;
  isEdited: ComputedRef<boolean>;
  /** What is saved now in the edited fields that somebody else changed too. */
  contested: ComputedRef<WorkItemEdits>;
  isContested: ComputedRef<boolean>;
  /** Whether the edit is on its way to the API. */
  isSaving: Readonly<Ref<boolean>>;
  /** Why the last change was not saved. */
  error: Readonly<ShallowRef<unknown>>;
  /** Edits without saving yet. */
  change(edits: WorkItemEdits): void;
  /**
   * Saves the edit. It does nothing while the user has to decide first: after somebody else changed the
   * same field, and after a refusal until they edit something again. Never throws.
   */
  commit(): Promise<void>;
  /** Saves the edit after the user saw why it is not saved yet. */
  saveAnyway(): Promise<void>;
  discard(): void;
  /** `focus` leads to the controls of a field, for whoever has to fill it in. */
  registerControls(focus: FocusField): void;
}

/**
 * Edits some `fields` of the open work item that belong together, such as both dates, and saves them by
 * themselves. An edit that is not saved stays on top of whatever state is loaded, and the page learns
 * about it through `reportUnsavedEdits()`.
 */
export function useWorkItemEdit(
  openItem: OpenWorkItem,
  fields: readonly (keyof WorkItemValues)[],
): WorkItemEdit {
  const stored = computed<WorkItemEdits>(() => {
    const item = openItem.item.value;
    return item ? keepFields(readWorkItemValues(item), (field) => fields.includes(field)) : {};
  });
  const edit = useRebasedEdit<WorkItemEdits>(() => stored.value);
  const isSaving = ref(false);
  const error = shallowRef<unknown>();
  /** What was not saved, so that nobody sends the same again unasked. */
  let refusedEdits: WorkItemEdits | undefined;
  let running: Promise<void> | undefined;
  let isRequested = false;

  function needsDecision(): boolean {
    return edit.isContested.value || isSame(refusedEdits, edit.edits.value);
  }

  /** The user can go on while a request is on its way, so this repeats until nothing is left to save. */
  async function saveRequested(mayOverwrite: boolean): Promise<void> {
    let isDecided = mayOverwrite;
    while (isRequested && edit.isEdited.value && (isDecided || !needsDecision())) {
      isRequested = false;
      isDecided = false;
      try {
        await edit.save(openItem.change);
        error.value = undefined;
        refusedEdits = undefined;
      } catch (failure) {
        error.value = failure;
        refusedEdits = edit.edits.value;
      }
    }
    isRequested = false;
  }

  function save(mayOverwrite: boolean): Promise<void> {
    isRequested = true;
    isSaving.value = true;
    running ??= saveRequested(mayOverwrite).finally(() => {
      running = undefined;
      isSaving.value = false;
    });
    return running;
  }

  const commit = (): Promise<void> => save(false);
  openItem.registerEdit(commit, edit.isEdited, () =>
    fields.filter((field) => field in edit.edits.value).map(toWorkItemFieldKey),
  );
  reportUnsavedEdits(edit.isEdited);

  return {
    content: edit.content,
    stored,
    isEdited: edit.isEdited,
    contested: edit.contested,
    isContested: edit.isContested,
    isSaving: readonly(isSaving),
    error,
    change(edits) {
      edit.content.value = { ...edit.content.value, ...edits };
    },
    commit,
    saveAnyway: () => save(true),
    discard() {
      edit.discard();
      error.value = undefined;
      refusedEdits = undefined;
    },
    registerControls: (focus) => openItem.registerControls(fields, focus),
  };
}
