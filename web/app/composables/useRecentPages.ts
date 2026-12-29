/** How many the navigation has room for. */
const MOST_RECENT_PAGES = 5;

interface RecentPages {
  /** The pages that the user opened last in the open workspace, the latest first. */
  links: ComputedRef<NavigationLink[]>;
  /** Remembers for the user alone that they opened the page now. */
  recordVisit(pageId: string): Promise<void>;
}

/**
 * The pages that the user opened last. The API says only which ones: the tree has their titles, and takes a
 * page away here too as soon as the user may not open it any more. Without a workspace, nothing is loaded.
 */
export function useRecentPages(): RecentPages {
  const { $api } = useNuxtApp();
  const workspace = useOpenWorkspace();
  const workspaceId = computed(() => workspace.value?.id);
  const { findLink } = useTreeLinks();

  const { data: pageIds, refresh } = useAsyncData(
    () => `workspace:${workspaceId.value ?? "none"}:recent-pages`,
    async (): Promise<string[]> => {
      if (!workspaceId.value) return [];
      return keepWithoutVerdict(loadIds(workspaceId.value), () => pageIds.value);
    },
    { dedupe: "defer", enabled: () => Boolean(workspaceId.value) },
  );

  async function loadIds(id: string): Promise<string[]> {
    const params = { path: { workspaceId: id }, query: { limit: MOST_RECENT_PAGES } };
    const recent = await unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/recent-pages", { params }),
    );
    return recent.map(({ page }) => page.id);
  }

  return {
    links: computed(() => (pageIds.value ?? []).flatMap((id) => findLink(id) ?? [])),
    async recordVisit(pageId) {
      if (!workspaceId.value) return;
      const params = { path: { workspaceId: workspaceId.value, pageId } };
      const path = "/api/v1/workspaces/{workspaceId}/recent-pages/{pageId}";
      try {
        await unwrap($api.PUT(path, { params }));
      } catch {
        // The page itself is there. Only the list of recent ones lacks it.
        return;
      }
      // An answer that is on its way may be from before the visit.
      await refresh({ dedupe: "cancel" });
    },
  };
}
