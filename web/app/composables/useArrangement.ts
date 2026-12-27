interface Arrangement {
  /** The IDs in the order that the user gave them. */
  arrangedIds: ComputedRef<string[]>;
  /** The order that the edit started from, which can be older than the current one. */
  originalIds: Readonly<Ref<string[]>>;
  isEdited: ComputedRef<boolean>;
  /** Whether somebody else changed the order since the edit started. */
  isOutdated: ComputedRef<boolean>;
  /** Puts something in the place of its neighbour. */
  move(id: string, step: -1 | 1): void;
  /** Starts from the order `ids`, with that of the user on top. */
  continueFrom(ids: string[]): void;
  discard(): void;
}

/**
 * Lets the user give what `readIds` lists another order, which is not saved yet. New and deleted items
 * are in sight at once and take nothing from the edit.
 */
export function useArrangement(readIds: () => string[]): Arrangement {
  const currentIds = computed(readIds);
  const originalIds = shallowRef(currentIds.value);
  const editedIds = shallowRef(currentIds.value);

  const arrangedIds = computed(() => arrangeLike(currentIds.value, editedIds.value));
  const isEdited = computed(() => !isSameOrder(editedIds.value, originalIds.value));
  const isOutdated = computed(
    () =>
      isEdited.value &&
      !isSameOrder(arrangeLike(currentIds.value, originalIds.value), currentIds.value),
  );

  function continueFrom(ids: string[]): void {
    editedIds.value = isEdited.value ? arrangeLike(ids, editedIds.value) : ids;
    originalIds.value = ids;
  }

  // An edit whose start is outdated keeps it, so that the user or the API can tell.
  watch(currentIds, (ids) => {
    if (!isOutdated.value) continueFrom(ids);
  });

  return {
    arrangedIds,
    originalIds,
    isEdited,
    isOutdated,
    move(id, step) {
      const ids = [...arrangedIds.value];
      const from = ids.indexOf(id);
      ids.splice(from, 1);
      ids.splice(from + step, 0, id);
      editedIds.value = ids;
    },
    continueFrom,
    discard() {
      editedIds.value = currentIds.value;
      originalIds.value = currentIds.value;
    },
  };
}
