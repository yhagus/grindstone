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
  const { categories, show } = useStatusCategories(workspaceId);
  const { loadCategories, arrangeCategories } = useStatusCategoryRequests(workspaceId);
  const { arrangedIds, originalIds, isEdited, move, continueFrom, discard } = useArrangement(() =>
    listIds(categories.value ?? []),
  );
  const wasSaved = ref(false);

  const arranged = computed(() =>
    arrangedIds.value.flatMap(
      (id) => categories.value?.find((category) => category.id === id) ?? [],
    ),
  );

  async function showCurrent(current: StatusCategory[]): Promise<void> {
    continueFrom(listIds(current));
    await show(current);
  }

  return {
    arranged,
    isEdited,
    isSaved: computed(() => wasSaved.value && !isEdited.value),
    move(categoryId, step) {
      move(categoryId, step);
      wasSaved.value = false;
    },
    async save() {
      if (!isEdited.value) return;
      try {
        await showCurrent(await arrangeCategories(arrangedIds.value, originalIds.value));
        wasSaved.value = true;
      } catch (failure) {
        if (isRefusal(failure, "STATUS_CATEGORY_CHANGED"))
          await showCurrent(await loadCategories());
        throw failure;
      }
    },
    discard,
  };
}

function listIds(categories: StatusCategory[]): string[] {
  return categories.map(({ id }) => id);
}
