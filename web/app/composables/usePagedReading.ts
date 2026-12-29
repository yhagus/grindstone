interface PagedReadingOptions<State> {
  /**
   * Asks the API for everything that `shown` has, and for what came since. It passes each request that it sends
   * to `noteRequests`.
   */
  read: (shown: State | undefined, noteRequests: NoteRequests) => Promise<State>;
  /** Hears of each answer just before it takes the place of `shown`. */
  onRead?: (fresh: State, shown: State | undefined) => void;
}

interface PagedReading<State> {
  /** `undefined` until it is loaded, and after the API refused it. */
  state: Readonly<ShallowRef<State | undefined>>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: Readonly<ShallowRef<unknown>>;
  /** Loads everything that is shown again. Only the last call counts. Returns whether the API gave a verdict. */
  load(noteRequests?: NoteRequests): Promise<boolean>;
  /** Tells that something changed, so that no answer from before takes that back. `update` shows it at once. */
  change(update?: (shown: State) => State): void;
  /** Takes everything away. */
  clear(): void;
  /**
   * Asks for one more page and adds it to what is shown. When that changed meanwhile, the page can have what is
   * gone, or belong elsewhere, so it asks again. `ask` returns `undefined` when there is no such page any more.
   */
  extend<Page>(
    ask: (shown: State) => Promise<Page> | undefined,
    add: (shown: State, page: Page) => State,
  ): Promise<void>;
}

/**
 * Holds a list that comes in pages and that both the user and others change while answers are on their way. Every
 * list that follows the live connection and loads more on request uses this, so that no late answer brings back
 * what was deleted or went out of reach.
 */
export function usePagedReading<State>({
  read,
  onRead,
}: PagedReadingOptions<State>): PagedReading<State> {
  const state: ShallowRef<State | undefined> = shallowRef();
  const failure = shallowRef<unknown>();
  let lastRead = 0;
  /** Counts everything that an answer from before does not know of. */
  let changes = 0;

  function show(shown: State | undefined): void {
    changes += 1;
    state.value = shown;
  }

  async function load(noteRequests: NoteRequests = () => undefined): Promise<boolean> {
    lastRead += 1;
    const request = lastRead;
    const changesBefore = changes;
    try {
      const fresh = await read(state.value, noteRequests);
      if (request !== lastRead) return true;
      if (changes !== changesBefore) return await load(noteRequests);
      onRead?.(fresh, state.value);
      show(fresh);
      failure.value = undefined;
      return true;
    } catch (error) {
      if (request !== lastRead) return true;
      if (isVerdict(error)) show(undefined);
      if (!state.value) failure.value = error;
      return isVerdict(error);
    }
  }

  async function extend<Page>(
    ask: (shown: State) => Promise<Page> | undefined,
    add: (shown: State, page: Page) => State,
  ): Promise<void> {
    const answer = state.value && ask(state.value);
    if (!answer) return;
    const changesBefore = changes;
    const page = await answer;
    if (changes !== changesBefore) return extend(ask, add);
    if (state.value) show(add(state.value, page));
  }

  return {
    state,
    failure,
    load,
    change(update) {
      show(state.value && update ? update(state.value) : state.value);
    },
    clear() {
      show(undefined);
      failure.value = undefined;
    },
    extend,
  };
}

interface CursorPage {
  items: readonly unknown[];
  /** Missing on the last page. */
  nextCursor?: string;
}

interface ReadingAgain<Page> {
  /** How many entries are shown now. */
  count: number;
  /** How many appear at once, and the most that the API puts into one answer. */
  atOnce: number;
  most: number;
  loadPage: (query: { limit: number; cursor?: string }) => Promise<Page>;
  noteRequests: NoteRequests;
}

/**
 * Reads a list from its start until at least as much is there as before, for the `read` of `usePagedReading()`.
 * Whatever else an answer has is that of the first page.
 */
export async function readAsMuchAgain<Page extends CursorPage>({
  count,
  atOnce,
  most,
  loadPage,
  noteRequests,
}: ReadingAgain<Page>): Promise<Page> {
  noteRequests(1);
  const first = await loadPage({ limit: Math.min(most, Math.max(atOnce, count)) });
  let { items, nextCursor } = first;
  while (nextCursor && items.length < count) {
    noteRequests(1);
    const page = await loadPage({ limit: atOnce, cursor: nextCursor });
    items = [...items, ...page.items];
    nextCursor = page.nextCursor;
  }
  return { ...first, items, nextCursor };
}
