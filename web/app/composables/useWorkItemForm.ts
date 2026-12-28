interface LoadedWorkItemForm {
  /** `undefined` until it is loaded. */
  form: ComputedRef<WorkItemForm | undefined>;
  /** Why there is no form. `LIST_WITHOUT_WORKFLOW` means that the list cannot hold work items yet. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The form stays when it gives no verdict. */
  reload(): Promise<void>;
}

/**
 * What the user can choose for a new work item in a list, for whoever may create one there. With `start`,
 * the form also has the values of that draft or template, as far as they can be set there.
 */
export function useWorkItemForm(
  workspaceId: string,
  listId: string,
  start?: FormStart,
): LoadedWorkItemForm {
  const { $api } = useNuxtApp();
  const query = {
    templateId: start?.kind === "template" ? start.id : undefined,
    draftId: start?.kind === "draft" ? start.id : undefined,
  };
  const params = { path: { workspaceId, listId }, query };
  const startKey = start ? `:${start.kind}:${start.id}:${start.revision}` : "";
  const { answer, failure, reload } = useSharedAnswer(
    `workspace:${workspaceId}:list:${listId}:work-item-form${startKey}`,
    () =>
      unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/lists/{listId}/work-item-form", { params }),
      ),
  );
  return { form: answer, failure, reload };
}
