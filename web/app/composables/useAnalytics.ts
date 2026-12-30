import type { components } from "~/generated/api";

export type AnalyticsQuery = components["schemas"]["AnalyticsServiceRunAnalyticsBody"];
export type AnalyticsResult = components["schemas"]["v1AnalyticsResult"];

interface LoadedAnalytics {
  result: Readonly<ShallowRef<AnalyticsResult | undefined>>;
  failure: Readonly<ShallowRef<unknown>>;
  reload(): Promise<boolean>;
}

/** Clear both the chart and its rows on a change of selection or access. */
export function useAnalytics(
  workspaceId: string,
  readQuery: () => AnalyticsQuery,
): LoadedAnalytics {
  const { $api, $live } = useNuxtApp();
  const { preferences } = usePreferences();
  const {
    state: result,
    failure,
    load,
    clear,
  } = usePagedReading<AnalyticsResult>({
    async read(_previous, noteRequests) {
      await $live.untilSubscribed(workspaceId);
      noteRequests(1);
      return unwrap(
        $api.POST("/api/v1/workspaces/{workspaceId}/analytics", {
          params: { path: { workspaceId } },
          body: { ...readQuery(), timeZone: readDeviceTimeZone() },
        }),
      );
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
    [readQuery, () => preferences.value.timeZone, () => preferences.value.firstWeekday],
    () => {
      clear();
      void load();
    },
    { immediate: true },
  );
  return { result, failure, reload: () => load() };
}
