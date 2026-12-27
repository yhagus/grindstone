import type { components } from "~/generated/api";

type Workspace = components["schemas"]["v1WorkspaceView"];

interface Page<Item> {
  items: Item[];
  total: number;
}

interface AssignerList<Item> {
  /** `undefined` until the list is there, and for a user who may not assign roles. */
  items: ComputedRef<Item[] | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The list stays when the API gives no verdict. */
  reload(): Promise<void>;
}

const LARGEST_PAGE = 100;

/**
 * Every page of a list that somebody with `membership.assign_roles` chooses from. It is loaded again
 * together with the permissions of the user, so also when they return to the tab. Everyone who asks for
 * the same `name` in a workspace shares one list.
 */
export function useAssignerList<Item>(
  workspace: MaybeRefOrGetter<Workspace>,
  name: string,
  loadPage: (query: { page: number; limit: number }) => Promise<Page<Item>>,
): AssignerList<Item> {
  const { can, permissions } = useWorkspacePermissions(workspace);
  const isAssigner = computed(() => can("membership.assign_roles"));

  const { data, error, refresh } = useAsyncData(
    `workspace:${toValue(workspace).id}:all-${name}`,
    async (): Promise<Item[]> => {
      try {
        return await loadEveryPage(loadPage);
      } catch (failure) {
        const known = data.value;
        if (known && !isVerdict(failure)) return known;
        throw failure;
      }
    },
    { deep: false, enabled: isAssigner, watch: [permissions] },
  );

  return {
    items: computed(() => (isAssigner.value ? data.value : undefined)),
    failure: computed(() => error.value?.cause),
    reload: () => refresh(),
  };
}

async function loadEveryPage<Item>(
  loadPage: (query: { page: number; limit: number }) => Promise<Page<Item>>,
): Promise<Item[]> {
  const items: Item[] = [];
  for (let page = 1; ; page++) {
    const answer = await loadPage({ page, limit: LARGEST_PAGE });
    items.push(...answer.items);
    if (answer.items.length === 0 || items.length >= answer.total) return items;
  }
}
