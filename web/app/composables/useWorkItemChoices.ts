import { workItemMessages } from "~/messages/workItems";

interface OfferedChoices {
  /** The types that the project offers. */
  types: readonly WorkItemType[];
  labels: readonly ProjectLabel[];
  /** Absent while the project does not estimate. */
  estimationScale?: EstimationScale;
}

interface WorkItemChoices {
  /** `undefined` until they are loaded, and for whoever may not read them. */
  offered: ComputedRef<OfferedChoices | undefined>;
  /** Whether the user may not read them. */
  areChoicesUnavailable: ComputedRef<boolean>;
  /** The most urgent first. */
  priorities: ComputedRef<readonly WorkItemPriority[]>;
  /**
   * The name of a type, priority, estimate or label, also of a type that the project no longer offers. Empty while
   * they are loaded.
   */
  nameChoice(id: string): string;
  reload(): Promise<void>;
}

/**
 * What an existing work item can be in its list, with the names for the IDs in it. It follows a move. Whoever reaches only a
 * folder may not read the settings of its project. They get the choices from the form of the list, if they
 * can create work items there.
 */
export function useWorkItemChoices(
  workspaceId: string,
  readItem: () => Pick<WorkItem, "projectId" | "listId">,
): WorkItemChoices {
  const { $api } = useNuxtApp();
  const messages = useMessages(workItemMessages);
  const { tree } = useWorkspaceTree();
  const types = useWorkItemTypes(workspaceId);
  const priorities = useWorkItemPriorities(workspaceId);

  async function loadFromProject(): Promise<OfferedChoices> {
    const params = { path: { workspaceId, projectId: readItem().projectId } };
    const settings = await unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/projects/{projectId}/work-item-settings", {
        params,
      }),
    );
    return {
      types: settings.types.filter(({ isAvailable }) => isAvailable),
      labels: settings.labels,
      estimationScale: settings.estimationScale,
    };
  }

  function loadFromForm(): Promise<OfferedChoices> {
    const params = { path: { workspaceId, listId: readItem().listId } };
    return unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/lists/{listId}/work-item-form", { params }),
    );
  }

  /** `null` when the user may read them nowhere. */
  async function load(): Promise<OfferedChoices | null> {
    try {
      return await loadFromProject();
    } catch (failure) {
      if (!isRefusal(failure, "NOT_FOUND")) throw failure;
      const list = tree.value?.find(readItem().listId);
      return list?.permissions.includes("work_item.create") ? loadFromForm() : null;
    }
  }

  const { answer, failure, reload } = useSharedAnswer(
    () => `workspace:${workspaceId}:list:${readItem().listId}:work-item-choices`,
    load,
  );

  const names = computed(() => {
    const known = [
      ...(types.entries.value ?? []),
      ...(priorities.entries.value ?? []),
      ...(answer.value?.labels ?? []),
      ...listEstimates(answer.value?.estimationScale),
    ];
    return new Map(known.map(({ id, name }) => [id, name]));
  });
  const isLoading = computed(
    () =>
      (answer.value === undefined && !failure.value) ||
      (!types.entries.value && !types.failure.value) ||
      (!priorities.entries.value && !priorities.failure.value),
  );

  return {
    offered: computed(() => answer.value ?? undefined),
    areChoicesUnavailable: computed(() => answer.value === null),
    priorities: computed(() => priorities.entries.value ?? []),
    nameChoice: (id) => names.value.get(id) ?? (isLoading.value ? "" : messages.value.unnamed),
    async reload() {
      await Promise.all([reload(), types.reload(), priorities.reload()]);
    },
  };
}
