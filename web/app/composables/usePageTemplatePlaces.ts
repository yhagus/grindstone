/** Where a template can be offered. */
export type PageTemplatePlace = "project" | "workspace";

/** Where the user may add a template with the text of a page. Nowhere means that nothing offers it. */
export function usePageTemplatePlaces(): (entry: TreeEntry) => PageTemplatePlace[] {
  const { tree } = useWorkspaceTree();
  const { can } = useWorkspacePermissions(useOpenWorkspace());

  return ({ projectId }) => {
    const project = tree.value?.find(projectId);
    const canUseProject =
      project?.kind === "project" &&
      !(!project.isPathOnly && project.archivedAt) &&
      project.permissions.includes("project.update");
    return [
      ...(canUseProject ? (["project"] as const) : []),
      ...(can("workspace.update") ? (["workspace"] as const) : []),
    ];
  };
}
