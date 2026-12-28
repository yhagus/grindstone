import { countPages } from "./pages";

interface CursorPart<Item> {
  items: Item[];
  total: number;
  /** Absent on the last part. */
  nextCursor?: string;
}

interface NumberedPage<Item> {
  items: Item[];
  total: number;
  page: number;
  limit: number;
  /** Follows the cursors, because `total` can change while somebody goes through the pages. */
  pages: number;
}

const PAGE_SIZE = 20;
/** The most that one request can skip on the way to a page that nobody has opened yet. */
const PAGES_SKIPPED_AT_ONCE = 5;

/**
 * Numbered pages of a list that the API hands out with cursors. Each page starts right after the last item of
 * the page before it, so that going through them shows every item once, whatever comes or goes meanwhile.
 * `loadPart` has to ask for the same query every time.
 */
export function createCursorPages<Item>(
  loadPart: (part: { cursor?: string; limit: number }) => Promise<CursorPart<Item>>,
): (page: number) => Promise<NumberedPage<Item>> {
  /** The cursor that leads to each page but the first. */
  const cursors = new Map<number, string>();

  /** Follows the list to `asked`, or to its last page when it ends before that. */
  async function findPage(asked: number): Promise<number> {
    let page = asked;
    let reached = Math.max(1, ...[...cursors.keys()].filter((known) => known <= page));
    while (reached < page) {
      const skipped = Math.min(page - reached, PAGES_SKIPPED_AT_ONCE);
      const limit = skipped * PAGE_SIZE;
      const { items, nextCursor } = await loadPart({ cursor: cursors.get(reached), limit });
      if (nextCursor) {
        reached += skipped;
        cursors.set(reached, nextCursor);
      } else {
        page = reached + countPages({ total: items.length, limit: PAGE_SIZE }) - 1;
      }
    }
    return page;
  }

  async function loadPage(asked: number): Promise<NumberedPage<Item>> {
    const page = await findPage(asked);
    const part = await loadPart({ cursor: cursors.get(page), limit: PAGE_SIZE });
    if (part.items.length === 0 && page > 1) {
      // Everything on this page is gone.
      cursors.delete(page);
      return loadPage(page - 1);
    }
    if (part.nextCursor) cursors.set(page + 1, part.nextCursor);
    else cursors.delete(page + 1);
    const { items, total } = part;
    const counted = countPages({ total, limit: PAGE_SIZE });
    const pages = part.nextCursor ? Math.max(page + 1, counted) : page;
    return { items, total, page, limit: PAGE_SIZE, pages };
  }

  return async (page) => {
    try {
      return await loadPage(page);
    } catch (failure) {
      // The API may not know the cursors any more. The next attempt finds the page from the start.
      cursors.clear();
      throw failure;
    }
  };
}
