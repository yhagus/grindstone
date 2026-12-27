import type { components } from "~/generated/api";
import type { Page } from "~/utils/everyPage";

type Workspace = components["schemas"]["v1WorkspaceView"];

export interface AssignerList<Item> {
  /** `undefined` until the list is there, and for a user who may not assign roles. */
  items: ComputedRef<Item[] | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The list stays when the API gives no verdict. */
  reload(): Promise<void>;
}

/**
 * Every page of a list that somebody with `membership.assign_roles` chooses from. It is loaded again
 * together with the permissions of the user, so also when they return to the tab. Everyone who asks for
 * the same `name` in a workspace shares one list. `ownPermissions` are those of the user where the roles
 * are assigned. Without it, the ones in the whole workspace count.
 */
export function useAssignerList<Item>(
  workspace: MaybeRefOrGetter<Workspace>,
  name: string,
  loadPage: (query: { page: number; limit: number }) => Promise<Page<Item>>,
  ownPermissions?: MaybeRefOrGetter<readonly WorkspacePermission[]>,
): AssignerList<Item> {
  const { permissions: inWorkspace } = useWorkspacePermissions(workspace);
  const permissions = computed(() => toValue(ownPermissions) ?? inWorkspace.value);
  const isAssigner = computed(() => permissions.value.includes("membership.assign_roles"));

  const { data, error, refresh } = useAsyncData(
    `workspace:${toValue(workspace).id}:all-${name}`,
    (): Promise<Item[]> => keepWithoutVerdict(loadEveryPage(loadPage), () => data.value),
    { deep: false, enabled: isAssigner, watch: [permissions] },
  );

  return {
    items: computed(() => (isAssigner.value ? data.value : undefined)),
    failure: computed(() => error.value?.cause),
    reload: () => refresh(),
  };
}
