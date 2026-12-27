interface CheckedList {
  listId: string;
  workflow: ListWorkflow["workflow"];
}

interface CheckedWorkflow {
  /** The workflow with what the user may see of its requirements there. `undefined` until it is known. */
  checked: ComputedRef<Workflow | undefined>;
  /** Whether the list has another workflow, so that a check there makes no sense. */
  isOtherWorkflow: ComputedRef<boolean>;
  /** Why the workflow of the list is not loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  reload(): Promise<void>;
}

/**
 * The open workflow as it counts in the list `listId`, where the user may see more or fewer fields than in
 * the whole workspace. Without a list, it is the open workflow itself.
 */
export function useCheckedWorkflow(
  workspaceId: string,
  readWorkflow: () => Workflow,
  listId: Ref<string>,
): CheckedWorkflow {
  const { loadListWorkflow } = useWorkflowRequests(workspaceId);

  const { data, error, refresh } = useAsyncData(
    () => `workspace:${workspaceId}:checked-list:${listId.value || "none"}`,
    async (): Promise<CheckedList | undefined> => {
      const asked = listId.value;
      if (!asked) return undefined;
      return keepWithoutVerdict(
        loadListWorkflow(asked).then(({ workflow }) => ({ listId: asked, workflow })),
        () => loaded.value,
      );
    },
    { enabled: () => Boolean(listId.value), watch: [() => readWorkflow().updatedAt] },
  );
  // Nuxt keeps the answer for the previous list until the next one arrives.
  const loaded = computed(() => (data.value?.listId === listId.value ? data.value : undefined));
  onScopeDispose(onTabReturn(() => void refresh()));

  const isOtherWorkflow = computed(
    () => loaded.value !== undefined && loaded.value.workflow?.id !== readWorkflow().id,
  );
  return {
    checked: computed(() => {
      if (!listId.value) return readWorkflow();
      return isOtherWorkflow.value ? undefined : loaded.value?.workflow;
    }),
    isOtherWorkflow,
    failure: computed(() => (listId.value ? error.value?.cause : undefined)),
    reload: () => refresh(),
  };
}
