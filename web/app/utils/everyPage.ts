export interface Page<Item> {
  items: Item[];
  total: number;
}

/** The most that the API puts into one answer. */
const LARGEST_PAGE = 100;

/** Every item of a list that the API hands out in pages. */
export async function loadEveryPage<Item>(
  loadPage: (query: { page: number; limit: number }) => Promise<Page<Item>>,
): Promise<Item[]> {
  const items: Item[] = [];
  for (let page = 1; ; page++) {
    const answer = await loadPage({ page, limit: LARGEST_PAGE });
    items.push(...answer.items);
    if (answer.items.length === 0 || items.length >= answer.total) return items;
  }
}
