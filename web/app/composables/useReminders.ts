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

  let hasAsked = false;

  function readPage(cursor?: string) {
    return unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/reminders", {
        params: { path, query: { limit: REMINDERS_AT_ONCE, cursor } },
      }),
    );
  }

  async function readAsMuch(
    shown: ReminderList | undefined,
    noteRequests: NoteRequests,
  ): Promise<ReminderList> {
    // Otherwise, nobody would learn of a change between the first answer and the first message.
    if (!hasAsked) await $live.untilSubscribed(workspaceId);
    hasAsked = true;
    const count = shown?.items.length ?? 0;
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

  const {
    state: list,
    failure,
    load,
    change,
    clear,
    extend,
  } = usePagedReading<ReminderList>({ read: readAsMuch });
  const reading = createLiveReading(load, () =>
    Math.max(1, Math.ceil((list.value?.items.length ?? 0) / REMINDERS_AT_ONCE)),
  );
  void load();
  onScopeDispose(onTabReturn(reading.request));
  watch(saved, (reminder) => {
    if (reminder) reading.requestOwn();
  });
  useLiveUpdates(workspaceId, (message) => {
    if (message.type === "refused") return clear();
    // What a rule or a review does to the inbox or a work item has a message of its own.
    if (["views", "automation_runs", "approvals"].includes(message.type) || !hasAsked) return;
    if (message.type === "work_items" || message.type === "pages") hideSources(message.removed);
    reading.request();
  });

  /** Takes away what the reminders say about these work items or pages before the API is asked. */
  function hideSources(lostIds: readonly string[]): void {
    if (lostIds.length === 0) return;
    change((shown) => ({
      ...shown,
      items: shown.items.map((reminder) => hideReminderSource(reminder, lostIds)),
    }));
  }

  return {
    reminders: computed(() => list.value?.items),
    failure,
    hasMore: computed(() => list.value?.nextCursor !== undefined),
    loadMore: () =>
      extend(
        ({ nextCursor }) => (nextCursor ? readPage(nextCursor) : undefined),
        ({ items }, page) => ({
          items: addReminders(items, page.items),
          nextCursor: page.nextCursor,
        }),
      ),
    reload: () => load(),
    async cancel({ id }) {
      await unwrap(
        $api.DELETE("/api/v1/workspaces/{workspaceId}/reminders/{reminderId}", {
          params: { path: { workspaceId, reminderId: id } },
        }),
      );
      change((shown) => ({
        ...shown,
        items: shown.items.filter((reminder) => reminder.id !== id),
      }));
      reading.requestOwn();
    },
  };
}

/** A later page can have a reminder again whose time changed meanwhile. The one that is shown stays. */
function addReminders(shown: readonly Reminder[], others: readonly Reminder[]): Reminder[] {
  const known = new Set(shown.map(({ id }) => id));
  return [...shown, ...others.filter(({ id }) => !known.has(id))];
}
