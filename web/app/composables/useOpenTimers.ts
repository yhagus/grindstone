interface OpenTimers {
  /** The running and paused timers of the user in the workspace. `undefined` until they are loaded. */
  timers: ComputedRef<readonly OpenTimer[] | undefined>;
  /** Whether it is known that they cannot be loaded now. */
  hasFailed: ComputedRef<boolean>;
  reload(): Promise<boolean>;
  /** Each change shows at once. After a refusal, the timers are read again before it is thrown. */
  start(item: OpenTimerItem, description: string): Promise<void>;
  step(timer: OpenTimer, step: TimerStep): Promise<void>;
  stop(timer: OpenTimer, description?: string): Promise<TimeEntry>;
  describe(timer: OpenTimer, description: string): Promise<void>;
  discard(timer: OpenTimer): Promise<void>;
  /** Takes away the timers on these work items, or all. */
  hide(itemIds?: readonly string[]): void;
}

/**
 * The timers of the user in the workspace, which everyone who calls this shares. `<OpenTimersMenu>` in the frame
 * loads them and follows the live connection.
 */
export function useOpenTimers(workspaceId: string): OpenTimers {
  const requests = useTimeEntryRequests(workspaceId);
  const {
    state: timers,
    failure,
    load,
    change,
    clear,
  } = useSharedState(`workspace:${workspaceId}:open-timers`, () =>
    usePagedReading<readonly OpenTimer[]>({ read: () => requests.listTimers() }),
  );

  /** Shows `changed`, or nothing in the place of a timer that is recorded or gone. */
  function show(entryId: string, changed?: OpenTimer): void {
    // The first answer is not there yet, or failed.
    if (!timers.value) return void load();
    change((shown) => {
      const others = shown.filter(({ entry }) => entry.id !== entryId);
      if (!changed || changed.entry.state === "recorded") return others;
      return changed.entry.state === "running" ? [changed, ...others] : [...others, changed];
    });
  }

  async function send<Result>(request: Promise<Result>): Promise<Result> {
    try {
      return await request;
    } catch (failed) {
      if (isVerdict(failed)) await load();
      throw failed;
    }
  }

  return {
    timers: computed(() => timers.value),
    hasFailed: computed(() => failure.value !== undefined),
    reload: () => load(),
    async start(item, description) {
      const entry = await send(requests.start(item.id, description));
      show(entry.id, { item, entry });
    },
    async step({ item, entry }, step) {
      show(entry.id, { item, entry: await send(requests.step(item.id, entry, step)) });
    },
    async stop({ item, entry }, description) {
      const stopped = await send(requests.stop(item.id, entry, description));
      show(entry.id);
      return stopped;
    },
    async describe({ item, entry }, description) {
      const described = await send(requests.correct(item.id, entry, { description }));
      show(entry.id, { item, entry: described });
    },
    async discard({ item, entry }) {
      await send(requests.remove(item.id, entry));
      show(entry.id);
    },
    hide(itemIds) {
      if (!itemIds) return clear();
      if (itemIds.length === 0) return;
      change((shown) => shown.filter(({ item }) => !itemIds.includes(item.id)));
    },
  };
}

/** Keeps the open timers up to date for as long as the calling component is there. Only the frame calls this. */
export function followOpenTimers(workspaceId: string): void {
  const { $live } = useNuxtApp();
  const { reload, hide } = useOpenTimers(workspaceId);

  const reading = createLiveReading(
    async (noteRequests) => {
      noteRequests(1);
      return reload();
    },
    () => 1,
  );

  async function readFirst(): Promise<void> {
    // Otherwise, nobody would learn of a change between the first answer and the first message.
    await $live.untilSubscribed(workspaceId);
    if (!(await reload())) reading.retry();
  }
  void readFirst();

  useLiveUpdates(workspaceId, (message) => {
    switch (message.type) {
      case "refused":
        return hide();
      case "work_items":
        // The API tells only the person of a timer about it, and names nothing but the work item.
        hide(message.removed);
        return reading.request();
      case "refresh":
        return reading.request();
      case "subscribed":
        if (!message.isFirst) reading.request();
    }
  });
  onScopeDispose(onTabReturn(reading.request));
  useClockJump(reading.requestNow);
}
