interface MyWorkCountsControl {
  /** How many work items each group has, whatever the filter is. `undefined` until they are loaded. */
  counts: ComputedRef<MyWorkCounts | undefined>;
  /** Counts again after a change of the user's own, unless a message of the live connection leads to that. */
  checkOwnChange(): void;
}

/**
 * The counts of My Work, which follow the live connection. `reloadItems` loads the open group again when another
 * day begins, because its work items are others then.
 */
export function useMyWorkCounts(
  workspaceId: string,
  reloadItems: () => Promise<unknown>,
): MyWorkCountsControl {
  const { $api, $live } = useNuxtApp();
  const { answer: counts, reload } = useSharedAnswer(
    `workspace:${workspaceId}:my-work-counts`,
    () =>
      unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/my-work/counts", {
          params: { path: { workspaceId }, query: { timeZone: readDeviceTimeZone() } },
        }),
      ),
  );
  useLiveReload(workspaceId, reload, {
    isReadAtStart: true,
    isReadOnReturn: true,
    alsoAfter: "work_items",
  });
  useDayChange(() => Promise.all([reload(), reloadItems()]));

  return {
    counts,
    checkOwnChange() {
      if (!$live.isSubscribed(workspaceId)) void reload();
    },
  };
}
