interface AutomationAccess {
  /** Whether the user may see the automation rules that apply in the list, and with them their runs. */
  canReadIn(listId: string): boolean;
}

/** Knows where to offer what automation did. The API checks every request itself. */
export function useAutomationAccess(): AutomationAccess {
  const { tree } = useWorkspaceTree();
  return {
    canReadIn(listId) {
      const list = tree.value?.find(listId);
      return list !== undefined && canReadAutomation(list);
    },
  };
}

/**
 * The same for work items of which only the ID is known, such as those in the inbox. It asks for their lists, once
 * for each, and only for somebody who may see automation anywhere. Returns whether to offer the runs about a work
 * item, which is `false` until that is known.
 */
export function useItemAutomationAccess(
  workspaceId: string,
  readItemIds: () => readonly string[],
): (itemId: string) => boolean {
  const { tree } = useWorkspaceTree();
  const { canReadIn } = useAutomationAccess();
  const findItems = useWorkItemLookup(workspaceId);
  /** The lists by the IDs of their work items, without a list for one that the user cannot view. */
  const lists = shallowReactive(new Map<string, string | undefined>());

  const unknownIds = computed(() => {
    if (!tree.value || !holdsSomewhere(tree.value, AUTOMATION_READING_PERMISSIONS)) return [];
    return [...new Set(readItemIds())].filter((id) => !lists.has(id));
  });

  async function ask(noteRequests: NoteRequests): Promise<boolean> {
    const itemIds = unknownIds.value;
    if (itemIds.length === 0) return true;
    try {
      const found = await findItems(itemIds, noteRequests);
      for (const id of itemIds) lists.set(id, found.get(id)?.listId);
      return true;
    } catch (refusal) {
      return isVerdict(refusal);
    }
  }

  const reading = createLiveReading(ask, () => 1);
  watch(
    () => unknownIds.value.join(),
    (ids) => {
      if (ids) reading.request();
    },
    { immediate: true },
  );

  return (itemId) => {
    const listId = lists.get(itemId);
    return listId !== undefined && canReadIn(listId);
  };
}
