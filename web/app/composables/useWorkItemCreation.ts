/** What the form for a new work item opens with. */
export interface CreationRequest {
  /** Without a list, the form offers the one that fits the open page. */
  listId?: string;
  /** What the place of the button decides, such as the status of a column. It is no input of the user. */
  values?: Partial<NewWorkItem>;
  /** A draft of the user to go on with. It has its own list and values. */
  draftId?: string;
  /** A comment or passage to make the work item of. It gives the title, and a comment the description too. */
  source?: ConversionSource;
}

/** A work item that this tab created, for the lists that are on the page. */
export interface CreatedWorkItem {
  listId: string;
  projectId: string;
}

interface WorkItemCreationControl {
  /** Whether there is a list in which the user may create work items. */
  canCreate: ComputedRef<boolean>;
  /** Opens the form over the open page. Input that is in it already stays, and the form shows that. */
  openCreation(request?: CreationRequest): void;
}

/** Opens `<WorkItemCreationDialog>`, which every page of a workspace has, from wherever work comes up. */
export function useWorkItemCreation(): WorkItemCreationControl {
  const request = useCreationRequest();
  const { tree } = useWorkspaceTree();
  const { showDialog } = useFrameDialogs();

  return {
    canCreate: computed(
      () => tree.value !== undefined && listEveryCreatableList(tree.value).length > 0,
    ),
    openCreation(asked = {}) {
      showDialog("create-work-item");
      // Another object each time, so that the same request counts again.
      request.value = { ...asked };
    },
  };
}

/** The last request, for the dialog that answers it. */
export function useCreationRequest(): Ref<CreationRequest | undefined> {
  return useState<CreationRequest | undefined>("work-item-creation-request", () => undefined);
}

/** The work item that the dialog created last. Lists watch it to show the new one. */
export function useCreatedWorkItem(): Ref<CreatedWorkItem | undefined> {
  return useState<CreatedWorkItem | undefined>("created-work-item", () => undefined);
}
