/**
 * Sends a change of the open workflow with `send`, which receives its current state. Ends once the page
 * shows the state after the change, or after a refusal the current one.
 */
export type ChangeWorkflow = (send: (current: Workflow) => Promise<Workflow>) => Promise<Workflow>;

interface OpenWorkflow {
  /** The workflow at the address of the page, or `undefined` until the API names it. */
  workflow: ComputedRef<Workflow | undefined>;
  /** Why nothing is loaded. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The workflow stays when the API gives no verdict. */
  reload(): Promise<void>;
  change: ChangeWorkflow;
}

/**
 * The workflow of an open page. This is the only place that holds it, because one `updatedAt` covers the
 * workflow with everything in it, and each change of any part answers the whole. The parts of the page
 * read `workflow` and change it through `change`. When the API answers `WORKFLOW_CHANGED`, the current
 * state is loaded, and each part puts its own unsaved edit on top, for example with `useRebasedEdit()`.
 * Whoever may not read the workflows gets it through the list that `readListId` names, if it counts there.
 */
export function useWorkflow(
  workspaceId: string,
  readWorkflowId: () => string,
  readListId: () => string | undefined = () => undefined,
): OpenWorkflow {
  const { loadWorkflow, loadListWorkflow } = useWorkflowRequests(workspaceId);
  const workflowId = computed(() => readWorkflowId().toLowerCase());

  const { data, error, refresh } = useAsyncData(
    () => `workspace:${workspaceId}:workflow:${workflowId.value}`,
    async (): Promise<Workflow> => {
      const loaded = await keepWithoutVerdict(loadReadable(workflowId.value), () => workflow.value);
      // A change can end while an older state is on its way.
      return workflow.value && isLater(workflow.value, loaded) ? workflow.value : loaded;
    },
  );
  // Nuxt keeps the previous workflow until the one at another address arrives.
  const workflow = computed(() => (data.value?.id === workflowId.value ? data.value : undefined));

  async function loadReadable(id: string): Promise<Workflow> {
    try {
      return await loadWorkflow(id);
    } catch (failure) {
      const listId = readListId();
      if (!listId || !isRefusal(failure, "AUTH_FORBIDDEN")) throw failure;
      const { workflow: ofList } = await loadListWorkflow(listId);
      if (ofList?.id !== id) throw failure;
      return ofList;
    }
  }

  function show(current: Workflow): void {
    // The user may have opened another workflow meanwhile.
    if (current.id === workflowId.value) data.value = current;
  }

  async function sendChange(send: Parameters<ChangeWorkflow>[0]): Promise<Workflow> {
    if (!workflow.value) throw new Error("There is no open workflow to change");
    try {
      const changed = await send(workflow.value);
      show(changed);
      return changed;
    } catch (failure) {
      if (isRefusal(failure, "WORKFLOW_CHANGED")) show(await loadWorkflow(workflowId.value));
      if (isRefusal(failure, "NOT_FOUND")) await refresh();
      throw failure;
    } finally {
      // The properties of the parts follow the state only then.
      await nextTick();
    }
  }

  /** Two changes at once would refuse each other, so each waits for the one before it. */
  let lastChange: Promise<unknown> = Promise.resolve();

  return {
    workflow,
    failure: computed(() => error.value?.cause),
    reload: () => refresh(),
    change(send) {
      const result = lastChange.then(() => sendChange(send));
      lastChange = result.catch(() => undefined);
      return result;
    },
  };
}

function isLater(one: Workflow, other: Workflow): boolean {
  return one.id === other.id && Date.parse(one.updatedAt) > Date.parse(other.updatedAt);
}
