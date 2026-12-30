/** What the nodes in the text of a page show and do. */
interface PageResources extends Pick<OwnerAttachments, "requestLink" | "download"> {
  /** Absent for a reader outside the workspace, who gets no reference that leads anywhere. */
  workspaceSlug?: string;
  /** Whether the user can change the text now. */
  canEdit: ComputedRef<boolean>;
  /** `undefined` while it is not known what the reference names. */
  findReference(reference: Pick<PageReference, "kind" | "id">): PageReference | undefined;
}

const PAGE_RESOURCES: InjectionKey<PageResources> = Symbol("page resources");

/** Gives the nodes in the editor below the calling component their names, files and rights. */
export function providePageResources(resources: PageResources): void {
  provide(PAGE_RESOURCES, resources);
}

export function usePageResources(): PageResources {
  const resources = inject(PAGE_RESOURCES);
  if (!resources) throw new Error("There is no page around this component");
  return resources;
}
