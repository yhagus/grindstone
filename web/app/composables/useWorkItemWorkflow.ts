/** The workflow that counts for a work item, as `useListWorkflow()` loads it, also after a move into another list. */
export function useWorkItemWorkflow(
  workspaceId: string,
  readItem: () => WorkItem,
): ReturnType<typeof useListWorkflow> {
  const { tree } = useWorkspaceTree();
  return useListWorkflow(workspaceId, () => {
    const { listId } = readItem();
    const list = tree.value?.find(listId);
    return { id: listId, updatedAt: list && isReachedNode(list) ? list.updatedAt : "" };
  });
}
