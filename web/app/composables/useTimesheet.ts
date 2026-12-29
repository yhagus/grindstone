interface LoadedTimesheet {
  /** `undefined` until it is loaded, also after `readQuery` gives something else. */
  timesheet: Readonly<ShallowRef<Timesheet | undefined>>;
  /** Why nothing is loaded. */
  failure: Readonly<ShallowRef<unknown>>;
  /** Whether the user can have timesheets as files. It stays while another timesheet loads. */
  canExport: Readonly<Ref<boolean>>;
  /** Asks the API again. The timesheet stays when it gives no verdict. Returns whether it gave one. */
  reload(): Promise<boolean>;
}

/**
 * The timesheet that `readQuery` describes. Only the person who recorded time gets a live message about it, so the
 * time of others is read again when the user returns to the tab.
 */
export function useTimesheet(
  workspaceId: string,
  readQuery: () => TimesheetQuery,
): LoadedTimesheet {
  const { $api, $live, $settings } = useNuxtApp();
  const { preferences } = usePreferences();
  const canExport = ref(false);
  let hasAsked = false;

  async function read(
    _shown: Timesheet | undefined,
    noteRequests: NoteRequests,
  ): Promise<Timesheet> {
    // Otherwise, nobody would learn of a change between the first answer and the first message.
    if (!hasAsked) await $live.untilSubscribed(workspaceId);
    hasAsked = true;
    noteRequests(1);
    return unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/timesheet", {
        params: {
          path: { workspaceId },
          query: { ...readQuery(), timeZone: readDeviceTimeZone() },
        },
      }),
    );
  }

  const {
    state: timesheet,
    failure,
    load,
    change,
    clear,
  } = usePagedReading<Timesheet>({
    read,
    onRead: (fresh) => {
      canExport.value = fresh.canExport;
    },
  });
  const reading = createLiveReading(load, () => 1);

  useLiveUpdates(workspaceId, (message) => {
    if (message.type === "refused") {
      canExport.value = false;
      return clear();
    }
    if (message.type === "work_items") hideItems(message.removed);
    if (message.type === "views" || message.type === "comments" || message.type === "inbox") return;
    if (hasAsked) reading.request();
  });
  onScopeDispose(onTabReturn(reading.request));

  /** Takes away the work items that the user may no longer view before the API is asked for other sums. */
  function hideItems(itemIds: readonly string[]): void {
    if (itemIds.length === 0) return;
    change((shown) => ({
      ...shown,
      items: shown.items.filter(({ id }) => !itemIds.includes(id)),
    }));
  }

  watch(
    [
      () => readQuery().from,
      () => readQuery().to,
      () => readQuery().projectId,
      () => readQuery().personId,
    ],
    () => {
      clear();
      void load();
    },
  );
  watch([() => preferences.value.timeZone, () => preferences.value.firstWeekday], async () => {
    // The API reckons with the time zone and the weeks that the account has.
    await $settings.accountPreferences.save();
    await load();
  });
  void load();

  return { timesheet, failure, canExport, reload: () => load() };
}
