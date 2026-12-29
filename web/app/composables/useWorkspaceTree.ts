/** An answer of the API, or the previous one when it could not be asked. */
interface TreeState {
  tree: WorkspaceTree;
  isOutdated: boolean;
}

interface LoadedTree {
  /**
   * What the user finds in the open workspace, or `undefined` until the API says so. It shows the result of
   * the moves that the API has not answered yet.
   */
  tree: ComputedRef<WorkspaceTree | undefined>;
  /** Whether an answer is on its way, also while the tree from the previous one is there. */
  isLoading: ComputedRef<boolean>;
  /** Whether the API could not be asked the last time, so that the tree may miss a change. */
  isOutdated: ComputedRef<boolean>;
  /** Why there is no tree, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Forgets what is known about these pages, because the user may not view them any more. */
  hidePages(ids: readonly string[]): void;
  /** Asks the API again. The tree stays while this runs, and when the API gives no verdict. */
  reload(): Promise<void>;
}

/**
 * The projects, folders, lists and pages of the open workspace. Everyone who calls this shares one answer, which
 * `[workspace].vue` keeps up to date with `useTreeUpdates()`. A new answer replaces the whole tree, so
 * never keep an entry of it: keep the ID and look it up. Without a workspace, nothing is loaded.
 */
export function useWorkspaceTree(): LoadedTree {
  const { $api } = useNuxtApp();
  const workspace = useOpenWorkspace();
  const workspaceId = computed(() => workspace.value?.id);

  const { data, error, status, refresh } = useAsyncData(
    () => `workspace:${workspaceId.value ?? "none"}:tree`,
    async (): Promise<TreeState | undefined> => {
      if (!workspaceId.value) return undefined;
      return keepWithoutVerdict(loadTree(workspaceId.value), () =>
        saved.value ? { tree: saved.value.tree, isOutdated: true } : undefined,
      );
    },
    { dedupe: "defer", enabled: () => Boolean(workspaceId.value) },
  );

  async function loadTree(id: string): Promise<TreeState> {
    const params = { path: { workspaceId: id } };
    const answer = await unwrap($api.GET("/api/v1/workspaces/{workspaceId}/tree", { params }));
    return { tree: buildWorkspaceTree(id, answer), isOutdated: false };
  }

  // Nuxt keeps the answer for the previous workspace until the next one arrives.
  const saved = computed(() =>
    data.value?.tree.workspaceId === workspaceId.value ? data.value : undefined,
  );
  const { pendingMoves } = useTreeMemory();
  const ownMoves = computed(() =>
    pendingMoves.value.filter((move) => move.workspaceId === workspaceId.value),
  );
  const tree = computed(() => saved.value && ownMoves.value.reduce(previewMove, saved.value.tree));

  return {
    tree,
    isLoading: computed(() => status.value === "pending"),
    isOutdated: computed(() => saved.value?.isOutdated ?? false),
    failure: computed(() => (tree.value ? undefined : error.value?.cause)),
    hidePages(ids) {
      if (!saved.value || ids.length === 0) return;
      const { tree: known, isOutdated } = saved.value;
      data.value = { tree: hideEntries(known, new Set(ids)), isOutdated };
      // An answer that is on its way may still have them.
      if (status.value === "pending") void refresh({ dedupe: "cancel" });
    },
    async reload() {
      // An answer that is on its way may be from before the change.
      await refresh({ dedupe: "cancel" });
    },
  };
}
