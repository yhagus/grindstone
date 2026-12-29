/** The project, folder, list or page that the open page is about, if any. */
export function useOpenTreeEntry(): ComputedRef<TreeEntry | undefined> {
  const route = useRoute();
  const { tree } = useWorkspaceTree();

  return computed(() => {
    const { folder, list, page, identifier } = route.params;
    const nodeId = folder ?? list ?? page;
    if (nodeId) return tree.value?.find(String(nodeId).toLowerCase());
    if (!identifier) return undefined;
    const current = String(identifier).toUpperCase();
    return tree.value?.projects.find(
      (project) => !project.isPathOnly && project.identifier === current,
    );
  });
}
