/**
 * The keys of the properties in `readChanges()` that count for an approval which the new status in the same edit
 * needs. The API refuses both together. Empty while the workflows are loading, and without a new status.
 */
export function useBulkEditApprovals(
  workspaceId: string,
  readItems: () => readonly WorkItem[],
  readChanges: () => readonly BulkChange[],
): ComputedRef<string[]> {
  const { loadListWorkflow } = useWorkflowRequests(workspaceId);

  const statusId = computed(() => {
    const { value } = readChanges().find(({ property }) => property === "status") ?? {};
    return typeof value === "string" ? value : "";
  });
  const isWarningPossible = computed(() => statusId.value !== "" && readChanges().length > 1);
  const listIds = computed(() => [...new Set(readItems().map(({ listId }) => listId))].toSorted());

  // Without an answer there is no warning, and the refusal still explains itself.
  const { data: workflows } = useAsyncData(
    () => `workspace:${workspaceId}:bulk-edit-workflows:${listIds.value.join()}`,
    async (): Promise<Record<string, ListWorkflow["workflow"]>> => {
      const loaded = await Promise.all(
        listIds.value.map(async (listId) => [listId, (await loadListWorkflow(listId)).workflow]),
      );
      return Object.fromEntries(loaded);
    },
    { deep: false, enabled: () => isWarningPossible.value, watch: [isWarningPossible] },
  );

  return computed(() => {
    if (!isWarningPossible.value) return [];
    const materialKeys = new Set(
      readItems().flatMap(({ listId, statusId: fromStatusId }) =>
        listMaterialKeys(
          findApprovalPolicy(workflows.value?.[listId], {
            fromStatusId,
            toStatusId: statusId.value,
          }),
        ),
      ),
    );
    return readChanges().flatMap(({ property }) => (materialKeys.has(property) ? property : []));
  });
}
