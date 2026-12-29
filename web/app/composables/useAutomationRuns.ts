/** How many runs appear at once, and the most that the API puts into one answer. */
const RUNS_AT_ONCE = 20;
const MOST_RUNS = 100;

export interface AutomationRuns {
  /** The newest first. `undefined` until they are loaded. */
  runs: ComputedRef<readonly AutomationRun[] | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: Readonly<ShallowRef<unknown>>;
  hasEarlier: ComputedRef<boolean>;
  isLoadingEarlier: Readonly<Ref<boolean>>;
  /** Why the last call of `loadEarlier` brought nothing. */
  problem: Readonly<ShallowRef<unknown>>;
  loadEarlier(): Promise<void>;
  reload(): Promise<unknown>;
}

interface RunList {
  items: readonly AutomationRun[];
  nextCursor?: string;
}

/**
 * The automation runs of a rule or about a work item. It follows the live connection, so that a run in progress
 * shows its end: whatever changes, as much is loaded again as was there before.
 */
export function useAutomationRuns(
  workspaceId: string,
  subject: AutomationRunSubject,
): AutomationRuns {
  const { $live } = useNuxtApp();
  const { loadRuns } = useAutomationRequests(workspaceId);
  const isLoadingEarlier = ref(false);
  const problem = shallowRef<unknown>();

  async function readAsMuch(
    shown: RunList | undefined,
    noteRequests: NoteRequests,
  ): Promise<RunList> {
    // Otherwise, nobody would learn of a change between the first answer and the first message.
    if (!shown) await $live.untilSubscribed(workspaceId);
    const count = shown?.items.length ?? 0;
    const limit = Math.min(MOST_RUNS, Math.max(RUNS_AT_ONCE, count));
    noteRequests(1);
    let { items, nextCursor }: RunList = await loadRuns(subject, { limit });
    while (nextCursor && items.length < count) {
      noteRequests(1);
      const page = await loadRuns(subject, { limit: RUNS_AT_ONCE, cursor: nextCursor });
      items = [...items, ...page.items];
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
  } = usePagedReading<RunList>({ read: readAsMuch });
  const reading = createLiveReading(load, () =>
    Math.max(1, Math.ceil((list.value?.items.length ?? 0) / MOST_RUNS)),
  );
  void load();
  useLiveUpdates(workspaceId, (message) => {
    switch (message.type) {
      case "refused":
        return clear();
      case "work_items":
        return dropItems(message.removed);
      case "automation_runs":
        // The message names work items, so any of them can be about this rule.
        if (subject.kind === "rule" || message.changed.includes(subject.id)) reading.request();
        return;
      case "refresh":
        return reading.request();
      case "subscribed":
        if (!message.isFirst) reading.request();
    }
  });

  /** Takes away the runs about these work items at once, because the user may not view them any more. */
  function dropItems(itemIds: readonly string[]): void {
    const isShown = list.value?.items.some(({ workItem }) => itemIds.includes(workItem.id));
    if (!isShown) return;
    change((shown) => ({
      ...shown,
      items: shown.items.filter(({ workItem }) => !itemIds.includes(workItem.id)),
    }));
    reading.request();
  }

  return {
    runs: computed(() => list.value?.items),
    failure,
    hasEarlier: computed(() => list.value?.nextCursor !== undefined),
    isLoadingEarlier,
    problem,
    async loadEarlier() {
      if (isLoadingEarlier.value) return;
      isLoadingEarlier.value = true;
      problem.value = undefined;
      try {
        await extend(
          ({ nextCursor }) =>
            nextCursor ? loadRuns(subject, { limit: RUNS_AT_ONCE, cursor: nextCursor }) : undefined,
          (shown, page) => ({
            items: [...shown.items, ...page.items],
            nextCursor: page.nextCursor,
          }),
        );
      } catch (error) {
        problem.value = error;
      } finally {
        isLoadingEarlier.value = false;
      }
    },
    reload: () => load(),
  };
}
