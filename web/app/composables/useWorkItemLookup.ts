/** How many work items one request can name. */
export const MOST_NAMED = 100;

/**
 * Returns what finds work items by ID, wherever they are and also when they are archived. One that the user may
 * not view, or that is gone, is not among them. `readFields` gives the keys of the custom fields to load.
 */
export function useWorkItemLookup(
  workspaceId: string,
  readFields: () => readonly string[] = () => [],
): (itemIds: readonly string[], noteRequests?: NoteRequests) => Promise<Map<string, WorkItem>> {
  const queryWorkItems = useWorkItemQuery(workspaceId);

  async function ask(
    itemIds: string[],
    archived: boolean,
    fields: string[],
    noteRequests?: NoteRequests,
  ): Promise<readonly WorkItem[]> {
    noteRequests?.(1);
    try {
      const { items } = await queryWorkItems({ itemIds, limit: MOST_NAMED, archived, fields });
      return items;
    } catch (refusal) {
      const refused = listRefusedFields(refusal, fields);
      if (refused.length === 0) throw refusal;
      const others = fields.filter((key) => !refused.includes(key));
      return ask(itemIds, archived, others, noteRequests);
    }
  }

  async function find(
    itemIds: readonly string[],
    archived: boolean,
    noteRequests?: NoteRequests,
  ): Promise<[string, WorkItem][]> {
    const fields = readFields().slice(0, MOST_QUERIED_FIELDS);
    const answers = await Promise.all(
      splitInto(itemIds, MOST_NAMED).map((ids) => ask(ids, archived, fields, noteRequests)),
    );
    return answers.flat().map((item) => [item.id, item]);
  }

  return async (itemIds, noteRequests) => {
    const active = new Map(await find(itemIds, false, noteRequests));
    const others = itemIds.filter((id) => !active.has(id));
    return new Map([...active, ...(await find(others, true, noteRequests))]);
  };
}
