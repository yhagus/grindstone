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

  /** What can have roles of its own in the project, from the top down. */
  const places = computed(() => {
    const project = tree.value?.find(projectId);
    if (!tree.value || !project) return [];
    return listBranch(tree.value, project).filter(
      ({ isPathOnly, kind }) => !isPathOnly && (kind === "project" || kind === "folder"),
    );
  });

  function allowsEditing(held: readonly HeldPermission[]): boolean {
    return held.some(
      ({ name, target }) =>
        name === "work_item.edit_field" && (target === "" || target === fieldKey),
    );
  }

  /** Asks about one place after the other, because the first that allows it settles the question. */
  function listPlacesToAsk(readHeld: ReadHeldPermissions): readonly TreeEntry[] {
    const last = places.value.findIndex(({ id }) => {
      const held = readHeld(id);
      return !held || allowsEditing(held);
    });
    return last < 0 ? places.value : places.value.slice(0, last + 1);
  }
  const readHeldPermissions = usePlacePermissions(workspaceId, listPlacesToAsk);

  return computed(() =>
    places.value.some(({ id }) => allowsEditing(readHeldPermissions(id) ?? [])),
  );
}
