interface LoadedTree {
  /** What the user finds in the open workspace, or `undefined` until the API says so. */
  tree: ComputedRef<WorkspaceTree | undefined>;
  /** A move that the API has not answered yet. The tree shows its result already. */
  pendingMove: Ref<TreeMove | undefined>;
  /** Whether an answer is on its way, also while the tree from the previous one is there. */
  isLoading: ComputedRef<boolean>;
  /** Why there is no tree, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The tree stays while this runs, and when the API gives no verdict. */
  reload(): Promise<void>;
}

/**
 * The projects, folders and lists of the open workspace. Everyone who calls this shares one answer, which
 * `[workspace].vue` keeps up to date with `useTreeUpdates()`. A new answer replaces the whole tree, so
 * never keep an entry of it: keep the ID and look it up. Without a workspace, nothing is loaded.
 */
export function useWorkspaceTree(): LoadedTree {
  const { $api } = useNuxtApp();
  const workspace = useOpenWorkspace();
  const workspaceId = computed(() => workspace.value?.id);

  const { data, error, status, refresh } = useAsyncData(
    () => `workspace:${workspaceId.value ?? "none"}:tree`,
    async (): Promise<WorkspaceTree | undefined> => {
      if (!workspaceId.value) return undefined;
      return keepWithoutVerdict(loadTree(workspaceId.value), () => savedTree.value);
    },
    { dedupe: "defer", enabled: () => Boolean(workspaceId.value) },
  );

  async function loadTree(id: string): Promise<WorkspaceTree> {
    const params = { path: { workspaceId: id } };
    const [answer, features] = await Promise.all([
      unwrap($api.GET("/api/v1/workspaces/{workspaceId}/tree", { params })),
      HAS_FEATURE_SCREENS ? loadFeatures(id) : new Map<string, ProjectFeature[]>(),
    ]);
    return buildWorkspaceTree(id, answer, features);
  }

  /** The tree does not name the features of its projects, but the lists of projects do. */
  async function loadFeatures(id: string): Promise<Map<string, ProjectFeature[]>> {
    const lists = await Promise.all(
      [false, true].map((archived) =>
        loadEveryPage((page) => {
          const params = { path: { workspaceId: id }, query: { ...page, archived } };
          return unwrap($api.GET("/api/v1/workspaces/{workspaceId}/projects", { params }));
        }),
      ),
    );
    return new Map(
      lists
        .flat()
        .map((project) => [
          project.id,
          listOpenFeatures(project.features).filter(({ key }) => PROJECT_FEATURES[key].path),
        ]),
    );
  }

  // Nuxt keeps the answer for the previous workspace until the next one arrives.
  const savedTree = computed(() =>
    data.value?.workspaceId === workspaceId.value ? data.value : undefined,
  );
  const pendingMove = useState<TreeMove | undefined>("pending-tree-move", () => undefined);
  const tree = computed(() =>
    savedTree.value && pendingMove.value
      ? previewMove(savedTree.value, pendingMove.value)
      : savedTree.value,
  );

  return {
    tree,
    pendingMove,
    isLoading: computed(() => status.value === "pending"),
    failure: computed(() => (tree.value ? undefined : error.value?.cause)),
    async reload() {
      // An answer that is on its way may be from before the change.
      await refresh({ dedupe: "cancel" });
    },
  };
}
