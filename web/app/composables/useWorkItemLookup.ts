/** How many work items one request can name. */
const MOST_NAMED = 100;

/**
 * Returns what finds work items by ID, wherever they are and also when they are archived. One that the user may
 * not view, or that is gone, is not among them. `readFields` gives the keys of the custom fields to load.
 */
export function useWorkItemLookup(
  workspaceId: string,
  readFields: () => readonly string[] = () => [],
): (itemIds: readonly string[]) => Promise<Map<string, WorkItem>> {
  const queryWorkItems = useWorkItemQuery(workspaceId);

  async function ask(
    itemIds: string[],
    archived: boolean,
    fields: string[],
  ): Promise<readonly WorkItem[]> {
    try {
      const { items } = await queryWorkItems({ itemIds, limit: MOST_NAMED, archived, fields });
      return items;
    } catch (refusal) {
      const refused = listRefusedFields(refusal, fields);
      if (refused.length === 0) throw refusal;
      const others = fields.filter((key) => !refused.includes(key));
      return ask(itemIds, archived, others);
    }
  }

  async function find(
    itemIds: readonly string[],
    archived: boolean,
  ): Promise<[string, WorkItem][]> {
    const fields = readFields().slice(0, MOST_QUERIED_FIELDS);
    const answers = await Promise.all(
      splitInto(itemIds, MOST_NAMED).map((ids) => ask(ids, archived, fields)),
    );
    return answers.flat().map((item) => [item.id, item]);
  }

  return async (itemIds) => {
    const active = new Map(await find(itemIds, false));
    const others = itemIds.filter((id) => !active.has(id));
    return new Map([...active, ...(await find(others, true))]);
  };
}
