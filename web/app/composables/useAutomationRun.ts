interface LoadedAutomationRun {
  /** `undefined` until it is loaded, and once the user may not see it any more. */
  details: Readonly<ShallowRef<AutomationRunDetails | undefined>>;
  /** Why nothing is loaded. */
  failure: Readonly<ShallowRef<unknown>>;
  reload(): Promise<unknown>;
}

/** One automation run in full. It follows the live connection until the run has ended and after that. */
export function useAutomationRun(
  workspaceId: string,
  readRunId: () => string,
): LoadedAutomationRun {
  const { $live } = useNuxtApp();
  const { loadRun } = useAutomationRequests(workspaceId);

  const {
    state: details,
    failure,
    load,
    clear,
  } = usePagedReading<AutomationRunDetails>({
    async read(shown, noteRequests) {
      // Otherwise, nobody would learn of a change between the first answer and the first message.
      if (!shown) await $live.untilSubscribed(workspaceId);
      noteRequests(1);
      return loadRun(readRunId());
    },
  });
  const reading = createLiveReading(load, () => 1);

  watch(
    readRunId,
    () => {
      clear();
      void load();
    },
    { immediate: true },
  );
  useLiveUpdates(workspaceId, (message) => {
    const itemId = details.value?.run.workItem.id;
    const isAbout = (itemIds: readonly string[]): boolean =>
      itemId !== undefined && itemIds.includes(itemId);
    switch (message.type) {
      case "refused":
        return clear();
      case "work_items":
        if (isAbout(message.removed)) clear();
        else if (!isAbout(message.changed)) return;
        return reading.request();
      case "automation_runs":
        if (isAbout(message.changed)) reading.request();
        return;
      case "refresh":
        return reading.request();
      case "subscribed":
        if (!message.isFirst) reading.request();
    }
  });

  return { details, failure, reload: () => load() };
}
