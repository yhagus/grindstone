/**
 * What the text of a version refers to, as far as the user may know it now. The API names only what the present
 * text of the page refers to, and a version can have what is gone from there, so the names come from where the
 * user sees them anyway: the members, the tree, the work items and the files of the page.
 */
export function useVersionReferences(
  workspaceId: string,
  keys: ReadonlySet<string>,
  files: OwnerAttachments["files"],
): (reference: Pick<PageReference, "kind" | "id">) => PageReference | undefined {
  const listIds = (kind: PageReference["kind"]): string[] =>
    [...keys].filter((key) => key.startsWith(`${kind}:`)).map((key) => key.slice(kind.length + 1));
  const itemIds = listIds("work_item");

  const { tree } = useWorkspaceTree();
  // Without a mention, nobody has to load every member.
  const members = listIds("user").length > 0 ? useWorkspaceMembers(workspaceId).data : undefined;
  const findWorkItems = useWorkItemLookup(workspaceId);
  const { answer: workItems, reload: reloadWorkItems } = useSharedAnswer(
    `workspace:${workspaceId}:version-work-items:${itemIds.toSorted().join()}`,
    () => findWorkItems(itemIds),
  );
  if (itemIds.length > 0) {
    useLiveItems(workspaceId, () => itemIds, reloadWorkItems);
    useLiveReload(workspaceId, reloadWorkItems);
  }

  /** What is known about it. `isLoaded` tells whether nothing means that the user may not see it. */
  function lookUp({ kind, id }: Pick<PageReference, "kind" | "id">): {
    isLoaded: boolean;
    found?: Omit<PageReference, "kind" | "id" | "available">;
  } {
    switch (kind) {
      case "user": {
        const member = members?.value?.find(({ user }) => user.id === id);
        return { isLoaded: members?.value !== undefined, found: member?.user };
      }
      case "page": {
        const page = tree.value?.find(id);
        const isKnown = page?.kind === "page" && !page.isPathOnly;
        return { isLoaded: tree.value !== undefined, found: isKnown ? page : undefined };
      }
      case "work_item": {
        const item = workItems.value?.get(id);
        const found = item && { name: item.title, key: item.key };
        return { isLoaded: workItems.value !== undefined, found };
      }
      case "attachment":
        return {
          isLoaded: files.value !== undefined,
          found: files.value?.find((file) => file.id === id),
        };
    }
  }

  return ({ kind, id }) => {
    const { isLoaded, found } = lookUp({ kind, id });
    if (!found) return isLoaded ? { kind, id, available: false } : undefined;
    const { name, key, contentType, sizeBytes } = found;
    return { kind, id, available: true, name, key, contentType, sizeBytes };
  };
}
