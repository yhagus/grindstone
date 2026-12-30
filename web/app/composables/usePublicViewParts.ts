/** A group of a public view, or all of a view without groups. */
export interface PublicViewPart {
  /** Names the group in a request. `undefined` for a view without groups. */
  value: string | undefined;
  choice?: PublicView["groups"][number]["choice"];
  count: number;
  items: readonly PublicItem[];
  hasMore: boolean;
  /** Whether the reader asked for more, and with that wants to know when everything is there. */
  isExtended: boolean;
  isLoading: boolean;
  /** Why the last page did not come. */
  failure: PublicReadingFailure | undefined;
}

type PageOfPart = { group?: string; cursor?: string };

interface StoredPart extends PublicViewPart {
  nextCursor: string | undefined;
}

/**
 * The work items of a public view, which grow with `loadMore()`. `readPage` asks for one page. `onOutdated` runs when
 * there is no such page any more, because the view changed or is closed, so that everything has to be read again.
 */
export function usePublicViewParts(
  view: PublicView,
  readPage: (page: PageOfPart) => Promise<PublicView>,
  onOutdated: () => void,
): { parts: readonly PublicViewPart[]; loadMore(value: string | undefined): Promise<void> } {
  const parts = reactive(startParts(view));

  async function loadMore(value: string | undefined): Promise<void> {
    const part = parts.find((candidate) => candidate.value === value);
    if (!part || part.isLoading) return;
    part.isLoading = true;
    part.isExtended = true;
    part.failure = undefined;
    try {
      const { items, nextCursor } = await readPage({ group: value, cursor: part.nextCursor });
      part.items = [...part.items, ...items];
      part.nextCursor = nextCursor;
      part.hasMore = nextCursor !== undefined;
    } catch (error) {
      const failure = readPublicFailure(error);
      if (failure === "notFound") return onOutdated();
      part.failure = failure;
    } finally {
      part.isLoading = false;
    }
  }

  return { parts, loadMore };
}

function startParts(view: PublicView): StoredPart[] {
  const idle = { isExtended: false, isLoading: false, failure: undefined };
  if (view.groupBy === "") {
    const { items, nextCursor, total } = view;
    const hasMore = nextCursor !== undefined;
    return [{ ...idle, value: undefined, count: total, items, nextCursor, hasMore }];
  }
  return view.groups.map(({ value, choice, count, items, nextCursor }) => ({
    ...idle,
    value,
    choice,
    count,
    items,
    nextCursor,
    // Of many groups, the last ones come without work items.
    hasMore: nextCursor !== undefined || items.length < count,
  }));
}
