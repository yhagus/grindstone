interface CatalogOrder<Entry> {
  /** The entries in the order that the user gave them. */
  arranged: ComputedRef<Entry[]>;
  isEdited: ComputedRef<boolean>;
  /** Whether the last order is saved and the user has not changed it since. */
  isSaved: ComputedRef<boolean>;
  move(entryId: string, step: -1 | 1): void;
  /** Saves the order. After a refusal for another order, that of the user stays on top of the current one. */
  save(): Promise<void>;
  discard(): void;
}

/** Arranges the entries of a catalog. Nothing is sent before `save()`. */
export function useCatalogOrder<Entry extends CatalogEntry, Content extends CatalogContent>(
  catalog: EditableCatalog<Entry, Content>,
): CatalogOrder<Entry> {
  const { entries, show, load, refusals } = catalog;
  const { arrangedIds, originalIds, isEdited, move, continueFrom, discard } = useArrangement(() =>
    listIds(entries.value ?? []),
  );
  const wasSaved = ref(false);

  const arranged = computed(() =>
    arrangedIds.value.flatMap((id) => entries.value?.find((entry) => entry.id === id) ?? []),
  );

  async function showCurrent(current: Entry[]): Promise<void> {
    continueFrom(listIds(current));
    await show(current);
  }

  return {
    arranged,
    isEdited,
    isSaved: computed(() => wasSaved.value && !isEdited.value),
    move(entryId, step) {
      move(entryId, step);
      wasSaved.value = false;
    },
    async save() {
      if (!isEdited.value || !catalog.arrange) return;
      try {
        await showCurrent(await catalog.arrange(arrangedIds.value, originalIds.value));
        wasSaved.value = true;
      } catch (failure) {
        if (isRefusal(failure, refusals.changed)) await showCurrent(await load());
        throw failure;
      }
    },
    discard,
  };
}

function listIds(entries: CatalogEntry[]): string[] {
  return entries.map(({ id }) => id);
}
