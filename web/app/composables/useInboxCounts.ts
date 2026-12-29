interface InboxState {
  /** The workspace that all of this is about. */
  workspaceId?: string;
  counts?: InboxCounts;
  /** Counts what the changes of the user answered, so that no request from before that takes it back. */
  revision: number;
  /** Rises each time that a snooze can have ended, which no message tells. */
  wakeUps: number;
  /** The ends of the snoozes that the user chose in this tab. */
  chosenEnds: readonly string[];
}

/** After this, a snooze has surely ended for the API too. */
const END_MARGIN_MS = 500;
/** How soon to ask again when the API still says that a snooze lasts, because the clocks differ. */
const LATE_CHECK_MS = 15_000;
/** A timer of the browser holds no longer time. */
const LONGEST_TIMER_MS = 2 ** 31 - 1;
/** The most that the API puts into one answer. */
const MOST_ENTRIES = 100;

function inboxState(): Ref<InboxState> {
  return useState("inbox", () => ({ revision: 0, wakeUps: 0, chosenEnds: [] }));
}

interface InboxCountsControl {
  /** The unread notifications of each view in the open workspace. `undefined` until they are loaded. */
  counts: ComputedRef<InboxCounts | undefined>;
  /** Shows what the API answered to a change in the workspace. */
  showCounts(workspaceId: string, counts: InboxCounts): void;
  wakeUps: ComputedRef<number>;
  /** Says that the user set something aside until then. */
  noteSnooze(until: string): void;
}

/** The unread notifications, for the navigation and the inbox. The frame of the dashboard loads them. */
export function useInboxCounts(): InboxCountsControl {
  const state = inboxState();
  return {
    counts: computed(() => state.value.counts),
    showCounts(workspaceId, counts) {
      if (state.value.workspaceId !== workspaceId) return;
      state.value = { ...state.value, counts, revision: state.value.revision + 1 };
    },
    wakeUps: computed(() => state.value.wakeUps),
    noteSnooze(until) {
      state.value = { ...state.value, chosenEnds: [...state.value.chosenEnds, until] };
    },
  };
}

/**
 * Keeps the counts of the open workspace up to date on every page of it, also where a snooze ends. Only the
 * frame of the Staff dashboard calls this.
 */
export function followInboxCounts(): void {
  const { $api, $live } = useNuxtApp();
  const route = useRoute();
  const workspace = useOpenWorkspace();
  const state = inboxState();
  /** The workspace in which the API has refused the live connection. */
  const refusedId = ref<string>();
  const workspaceId = computed(() => {
    const id = workspace.value?.id;
    return id === refusedId.value ? undefined : id;
  });
  /** The first end among what is snoozed and unread, as the API told it last. */
  const storedEnd = ref<string>();
  let lastRead = 0;

  async function read(noteRequests: NoteRequests = () => undefined): Promise<boolean> {
    const id = workspaceId.value;
    if (!id) return true;
    lastRead += 1;
    const request = lastRead;
    const isOutdated = (): boolean => request !== lastRead || id !== workspaceId.value;
    try {
      await $live.untilSubscribed(id);
      if (isOutdated()) return true;
      const { revision } = state.value;
      noteRequests(1);
      const counts = await unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/inbox/counts", {
          params: { path: { workspaceId: id } },
        }),
      );
      if (isOutdated()) return true;
      if (revision !== state.value.revision) return await read(noteRequests);
      state.value = { ...state.value, workspaceId: id, counts };
      if (counts.snoozed > 0) noteRequests(1);
      const end = counts.snoozed > 0 ? await readFirstEnd(id) : undefined;
      if (!isOutdated()) storedEnd.value = end;
      return true;
    } catch (failure) {
      if (isOutdated()) return true;
      if (isVerdict(failure)) forget(id);
      return isVerdict(failure);
    }
  }

  async function readFirstEnd(id: string): Promise<string | undefined> {
    const { items } = await unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/inbox", {
        params: { path: { workspaceId: id }, query: { view: "snoozed", limit: MOST_ENTRIES } },
      }),
    );
    const ends = items.flatMap(({ notifications }) =>
      notifications.flatMap(({ snoozedUntil }) => snoozedUntil ?? []),
    );
    return findFirstEnd(ends);
  }

  /** Starts anew for the workspace with `id`, so that nothing of another one stays, not even a number. */
  function forget(id?: string): void {
    const { revision, wakeUps } = state.value;
    state.value = { workspaceId: id, revision, wakeUps, chosenEnds: [] };
    storedEnd.value = undefined;
  }

  const reading = createLiveReading(read, () => 1);
  watch(
    workspaceId,
    async (id) => {
      forget(id);
      if (!(await read())) reading.retry();
    },
    { immediate: true },
  );

  useLiveUpdates(workspaceId, (message) => {
    switch (message.type) {
      case "refused":
        refusedId.value = workspaceId.value;
        return;
      case "inbox":
      case "refresh":
        return reading.request();
      case "subscribed":
        if (!message.isFirst) reading.request();
        return;
      case "work_items":
      case "pages":
        // Work items and pages that go take their notifications along, which only counts while one is unread.
        if (Object.values(state.value.counts ?? {}).some((count) => count > 0)) reading.request();
    }
  });
  onScopeDispose(onTabReturn(reading.request));
  // Whoever lost the membership may have it again by then.
  watch(
    () => route.path,
    () => {
      refusedId.value = undefined;
    },
  );

  let timer: number | undefined;
  watch(
    [storedEnd, () => state.value.chosenEnds, () => state.value.wakeUps],
    ([stored, chosen]) => {
      window.clearTimeout(timer);
      const now = Date.now();
      const isAhead = (end: string): boolean => Date.parse(end) > now;
      const end = findFirstEnd([...(stored ? [stored] : []), ...chosen.filter(isAhead)]);
      if (!end) return;
      const delay = isAhead(end) ? Date.parse(end) - now + END_MARGIN_MS : LATE_CHECK_MS;
      timer = window.setTimeout(wakeUp, Math.min(delay, LONGEST_TIMER_MS));
    },
    { immediate: true },
  );
  onScopeDispose(() => window.clearTimeout(timer));

  function wakeUp(): void {
    state.value = { ...state.value, wakeUps: state.value.wakeUps + 1 };
    reading.request();
  }

  onScopeDispose(() => forget());
}

function findFirstEnd(ends: readonly string[]): string | undefined {
  return ends.toSorted((one, other) => Date.parse(one) - Date.parse(other))[0];
}
