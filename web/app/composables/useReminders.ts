/** How many reminders appear at once. */
const REMINDERS_AT_ONCE = 20;

export interface Reminders {
  /** Those of the user that did not arrive yet, the next one first. `undefined` until they are loaded. */
  reminders: ComputedRef<readonly Reminder[] | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: Readonly<ShallowRef<unknown>>;
  hasMore: ComputedRef<boolean>;
  loadMore(): Promise<void>;
  reload(): Promise<unknown>;
  cancel(reminder: Reminder): Promise<void>;
}

interface ReminderList {
  items: readonly Reminder[];
  nextCursor?: string;
}

/**
 * The reminders of the user in the workspace. It follows the live connection: whatever changes, as much is loaded
 * again as was there before.
 */
export function useReminders(workspaceId: string): Reminders {
  const { $api, $live } = useNuxtApp();
  const saved = useSavedReminder();
  const path = { workspaceId };

  const list = shallowRef<ReminderList>();
  const failure = shallowRef<unknown>();
  let lastRead = 0;
  let hasAsked = false;
  /** Counts what the user changed and what went away, so that no answer from before that brings it back. */
  let changes = 0;

  function readPage(cursor?: string) {
    return unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/reminders", {
        params: { path, query: { limit: REMINDERS_AT_ONCE, cursor } },
      }),
    );
  }

  async function readAsMuch(count: number, noteRequests: NoteRequests): Promise<ReminderList> {
    noteRequests(1);
    let { items, nextCursor } = await readPage();
    while (nextCursor && items.length < count) {
      noteRequests(1);
      const page = await readPage(nextCursor);
      items = addReminders(items, page.items);
      nextCursor = page.nextCursor;
    }
    return { items, nextCursor };
  }

  /** Only the last call counts. Returns whether the API gave a verdict. */
  async function load(noteRequests: NoteRequests = () => undefined): Promise<boolean> {
    lastRead += 1;
    const request = lastRead;
    // Otherwise, nobody would learn of a change between the first answer and the first message.
    if (!hasAsked) await $live.untilSubscribed(workspaceId);
    hasAsked = true;
    const changesBefore = changes;
    try {
      const fresh = await readAsMuch(list.value?.items.length ?? 0, noteRequests);
      if (request !== lastRead) return true;
      if (changes !== changesBefore) return await load(noteRequests);
      list.value = fresh;
      failure.value = undefined;
      return true;
    } catch (error) {
      if (request !== lastRead) return true;
      if (isVerdict(error)) list.value = undefined;
      if (!list.value) failure.value = error;
      return isVerdict(error);
    }
  }

  const reading = createLiveReading(load, () =>
    Math.max(1, Math.ceil((list.value?.items.length ?? 0) / REMINDERS_AT_ONCE)),
  );
  void load();
  onScopeDispose(onTabReturn(reading.request));
  watch(saved, (reminder) => {
    if (reminder) reading.requestOwn();
  });
  useLiveUpdates(workspaceId, (message) => {
    if (message.type === "refused") {
      changes += 1;
      list.value = undefined;
      return;
    }
    if (message.type === "views" || !hasAsked) return;
    if (message.type === "work_items") hideSources(message.removed);
    reading.request();
  });

  /** Takes away what the reminders say about these work items before the API is asked. */
  function hideSources(itemIds: readonly string[]): void {
    if (itemIds.length === 0) return;
    changes += 1;
    if (!list.value) return;
    const items = list.value.items.map((reminder) => hideReminderSource(reminder, itemIds));
    list.value = { ...list.value, items };
  }

  async function loadMore(): Promise<void> {
    const { nextCursor: cursor } = list.value ?? {};
    if (!cursor) return;
    const changesBefore = changes;
    const page = await readPage(cursor);
    // The list can end elsewhere since then, or have lost what this page still has.
    if (cursor !== list.value?.nextCursor || changes !== changesBefore) return loadMore();
    changes += 1;
    const items = addReminders(list.value.items, page.items);
    list.value = { items, nextCursor: page.nextCursor };
  }

  return {
    reminders: computed(() => list.value?.items),
    failure,
    hasMore: computed(() => list.value?.nextCursor !== undefined),
    loadMore,
    reload: () => load(),
    async cancel({ id }) {
      await unwrap(
        $api.DELETE("/api/v1/workspaces/{workspaceId}/reminders/{reminderId}", {
          params: { path: { workspaceId, reminderId: id } },
        }),
      );
      changes += 1;
      if (list.value) {
        const items = list.value.items.filter((reminder) => reminder.id !== id);
        list.value = { ...list.value, items };
      }
      reading.requestOwn();
    },
  };
}

/** A later page can have a reminder again whose time changed meanwhile. The one that is shown stays. */
function addReminders(shown: readonly Reminder[], others: readonly Reminder[]): Reminder[] {
  const known = new Set(shown.map(({ id }) => id));
  return [...shown, ...others.filter(({ id }) => !known.has(id))];
}
