import type { components } from "~/generated/api";

export type AnalyticsQuery = components["schemas"]["AnalyticsServiceRunAnalyticsBody"];
export type AnalyticsResult = components["schemas"]["v1AnalyticsResult"];

export type ReportPresentation = components["schemas"]["v1ReportSummary"]["presentation"];

interface LoadedAnalytics<Answer> {
  result: Readonly<ShallowRef<Answer | undefined>>;
  failure: Readonly<ShallowRef<unknown>>;
  reload(): Promise<boolean>;
}

/** Clear both the chart and its rows on a change of selection or access. */
export function useAnalytics(
  workspaceId: string,
  readQuery: () => AnalyticsQuery,
): LoadedAnalytics<AnalyticsResult> {
  const { $api } = useNuxtApp();
  return useAnalyticsReading(workspaceId, readQuery, () =>
    unwrap(
      $api.POST("/api/v1/workspaces/{workspaceId}/analytics", {
        params: { path: { workspaceId } },
        body: { ...readQuery(), timeZone: readDeviceTimeZone() },
      }),
    ),
  );
}

/** Saved and unsaved results lose their rows immediately on a live invalidation. */
export function useAnalyticsReading<Answer>(
  workspaceId: string,
  selection: () => unknown,
  request: () => Promise<Answer>,
): LoadedAnalytics<Answer> {
  const { $live } = useNuxtApp();
  const { preferences } = usePreferences();
  const {
    state: result,
    failure,
    load,
    clear,
  } = usePagedReading<Answer>({
    async read(_previous, noteRequests) {
      await $live.untilSubscribed(workspaceId);
      noteRequests(1);
      return request();
    },
  });
  const reading = createLiveReading(load, () => 1);
  function refresh(): void {
    clear();
    reading.request();
  }
  useLiveUpdates(workspaceId, (message) => {
    if (message.type === "refused") return clear();
    if (message.type === "subscribed" && message.isFirst) return;
    if (message.type === "views" || message.type === "comments" || message.type === "inbox") return;
    refresh();
  });
  onScopeDispose(onTabReturn(refresh));
  watch(
    [selection, () => preferences.value.timeZone, () => preferences.value.firstWeekday],
    () => {
      clear();
      void load();
    },
    { immediate: true },
  );
  return { result, failure, reload: () => load() };
}
