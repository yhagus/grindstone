interface StatusCategoryOrder {
  /** The categories in the order that the user gave them. */
  arranged: ComputedRef<StatusCategory[]>;
  isEdited: ComputedRef<boolean>;
  /** Whether the last order is saved and the user has not changed it since. */
  isSaved: ComputedRef<boolean>;
  move(categoryId: string, step: -1 | 1): void;
  /** Saves the order. After a refusal for another order, that of the user stays on top of the current one. */
  save(): Promise<void>;
  discard(): void;
}

/** Arranges the status categories of a workspace. Nothing is sent before `save()`. */
export function useStatusCategoryOrder(workspaceId: string): StatusCategoryOrder {
  const { categories } = useStatusCategories(workspaceId);
  const { loadCategories, arrangeCategories } = useStatusCategoryRequests(workspaceId);

  const currentIds = computed(() => listIds(categories.value ?? []));
  /** The order that the edit started from, which can be older than `currentIds`. */
  const originalIds = shallowRef(currentIds.value);
  const arrangedIds = shallowRef(currentIds.value);
  const wasSaved = ref(false);

  const shownIds = computed(() => arrangeLike(currentIds.value, arrangedIds.value));
  const arranged = computed(() =>
    shownIds.value.flatMap((id) => categories.value?.find((category) => category.id === id) ?? []),
  );
  const isEdited = computed(() => !isSameOrder(arrangedIds.value, originalIds.value));

  // New and deleted categories are in sight and take nothing from an edit. When somebody changed the
  // order of the others, the edit keeps its own start, so that the API can tell.
  watch(currentIds, (ids) => {
    const isRearranged = !isSameOrder(arrangeLike(ids, originalIds.value), ids);
    if (!isEdited.value || !isRearranged) continueFrom(ids);
  });

  /** Starts from the order `ids`, with that of the user on top. */
  function continueFrom(ids: string[]): void {
    arrangedIds.value = isEdited.value ? arrangeLike(ids, arrangedIds.value) : ids;
    originalIds.value = ids;
  }

  function showCurrent(current: StatusCategory[]): void {
    continueFrom(listIds(current));
    categories.value = current;
  }

  return {
    arranged,
    isEdited,
    isSaved: computed(() => wasSaved.value && !isEdited.value),
    move(categoryId, step) {
      const ids = [...shownIds.value];
      const from = ids.indexOf(categoryId);
      ids.splice(from, 1);
      ids.splice(from + step, 0, categoryId);
      arrangedIds.value = ids;
      wasSaved.value = false;
    },
    async save() {
      if (!isEdited.value) return;
      try {
        showCurrent(await arrangeCategories(shownIds.value, originalIds.value));
        wasSaved.value = true;
      } catch (failure) {
        if (isRefusal(failure, "STATUS_CATEGORY_CHANGED")) showCurrent(await loadCategories());
        throw failure;
      }
    },
    discard() {
      arrangedIds.value = currentIds.value;
      originalIds.value = currentIds.value;
    },
  };
}

function listIds(categories: StatusCategory[]): string[] {
  return categories.map(({ id }) => id);
}
