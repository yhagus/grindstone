/**
 * Whether the user may edit the field with `fieldKey` in some work items of a project, maybe only in their
 * own, so that a page can offer it before anybody chose one. Each work item says for itself whether it is
 * one of them.
 */
export function useFieldEditing(
  workspaceId: string,
  projectId: string,
  fieldKey: WorkItemFieldKey,
): ComputedRef<boolean> {
  const { tree } = useWorkspaceTree();

  /** The project, or the parts that the user reaches in it. Roles in them count for what they hold. */
  const places = computed(() => {
    const known = tree.value;
    const project = known?.find(projectId);
    if (!known || !project) return [];
    return listBranch(known, project).filter(
      (entry) => !entry.isPathOnly && !isReachedIn(known, entry.containerId),
    );
  });
  const readHeldPermissions = usePlacePermissions(workspaceId, () => places.value);

  return computed(() =>
    places.value.some(({ id }) =>
      readHeldPermissions(id).some(
        ({ name, target }) =>
          name === "work_item.edit_field" && (target === "" || target === fieldKey),
      ),
    ),
  );
}

function isReachedIn(tree: WorkspaceTree, containerId: string | undefined): boolean {
  return containerId !== undefined && tree.find(containerId)?.isPathOnly === false;
}
