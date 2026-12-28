/**
 * Follows whether the user may still view the work items that `readIds` gives, for whatever holds some itself, such
 * as an open control. A layout that no longer has one does not tell, because the work item can also just match
 * no more.
 */
export function useItemAccess(
  workspaceId: string,
  source: {
    readIds: () => readonly string[];
    /** Take away everything about these at once. */
    onLost: (itemIds: readonly string[]) => void;
    /** Hears the present state of the others whenever that was asked for. */
    onFound?: (items: readonly WorkItem[]) => void;
    /** The keys of the custom fields that `onFound` needs. */
    readFields?: () => readonly string[];
  },
): void {
  const findItems = useWorkItemLookup(workspaceId, source.readFields);

  async function check(noteRequests: NoteRequests): Promise<boolean> {
    const itemIds = source.readIds();
    try {
      const found = await findItems(itemIds, noteRequests);
      const lost = itemIds.filter((id) => !found.has(id));
      if (lost.length > 0) source.onLost(lost);
      source.onFound?.([...found.values()]);
      return true;
    } catch (refusal) {
      return isVerdict(refusal);
    }
  }

  const reading = createLiveReading(check, () =>
    Math.max(1, Math.ceil(source.readIds().length / MOST_NAMED)),
  );
  useLiveUpdates(workspaceId, (message) => {
    if (message.type === "work_items") {
      const lost = source.readIds().filter((id) => message.removed.includes(id));
      if (lost.length > 0) source.onLost(lost);
      return;
    }
    const isUnknown =
      message.type === "refresh" || (message.type === "subscribed" && !message.isFirst);
    if (isUnknown && source.readIds().length > 0) reading.request();
  });
}
