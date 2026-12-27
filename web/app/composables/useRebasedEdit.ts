interface RebasedEdit<Content> {
  /** What the form shows. Replace it to edit. */
  content: Ref<Content>;
  /** The fields that differ from the stored state. */
  edits: ComputedRef<Partial<Content>>;
  isEdited: ComputedRef<boolean>;
  /** What is stored now in the edited fields that somebody else changed too. */
  contested: ComputedRef<Partial<Content>>;
  isContested: ComputedRef<boolean>;
  /**
   * Sends the edits. `send` ends once `readStored` gives the state after that, also after a refusal. What
   * the user typed meanwhile stays, and after a refusal the whole edit.
   */
  save(send: (edits: Partial<Content>) => Promise<unknown>): Promise<void>;
  discard(): void;
}

/**
 * Edits a copy of the stored state that `readStored` gives. Whenever that changes, the edit moves on top
 * of the new state, so that nobody loses what they typed.
 */
export function useRebasedEdit<Content extends Record<string, string>>(
  readStored: () => Content,
): RebasedEdit<Content> {
  const original: Ref<Content> = shallowRef(readStored());
  const content: Ref<Content> = shallowRef(original.value);
  const contestedFields = shallowRef<string[]>([]);
  let isSaving = false;

  const edits = computed(() => findDifferences(original.value, content.value));
  const contested = computed(() => {
    const stored = findDifferences(content.value, original.value);
    for (const field in stored) {
      if (!contestedFields.value.includes(field)) delete stored[field];
    }
    return stored;
  });

  /** Shows the stored state, with what the user changed since `before` on top. A field that is gone goes. */
  function continueFrom(before: Content): void {
    const stored = readStored();
    const changed = findDifferences(before, content.value);
    for (const field in changed) {
      if (!(field in stored)) delete changed[field];
    }
    content.value = { ...stored, ...changed };
    original.value = stored;
  }

  /** The same after a change that was not the user's own. */
  function continueAfterOthers(): void {
    const changed = Object.keys(findDifferences(original.value, readStored()));
    const edited = Object.keys(edits.value);
    const both = changed.filter((field) => edited.includes(field));
    contestedFields.value = [...contestedFields.value, ...both];
    continueFrom(original.value);
  }

  watch(readStored, () => {
    // `save` does this itself, because it knows whose change it was.
    if (!isSaving) continueAfterOthers();
  });

  return {
    content,
    edits,
    isEdited: computed(() => Object.keys(edits.value).length > 0),
    contested,
    isContested: computed(() => Object.keys(contested.value).length > 0),
    async save(send) {
      const sent = content.value;
      isSaving = true;
      try {
        await send(edits.value);
        contestedFields.value = [];
        continueFrom(sent);
      } catch (failure) {
        continueAfterOthers();
        throw failure;
      } finally {
        isSaving = false;
      }
    },
    discard() {
      content.value = original.value;
      contestedFields.value = [];
    },
  };
}

/** The fields of `edited` that differ from `original`. */
function findDifferences<Content extends Record<string, string>>(
  original: Content,
  edited: Content,
): Partial<Content> {
  const differences: Partial<Content> = { ...edited };
  for (const field in differences) {
    if (edited[field] === original[field]) delete differences[field];
  }
  return differences;
}
