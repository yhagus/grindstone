interface LoadedWorkItemForm {
  /** `undefined` until it is loaded. */
  form: ComputedRef<WorkItemForm | undefined>;
  /** Why there is no form. `LIST_WITHOUT_WORKFLOW` means that the list cannot hold work items yet. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The form stays when it gives no verdict. */
  reload(): Promise<void>;
}

/** What the user can choose for a new work item in a list, for whoever may create one there. */
export function useWorkItemForm(workspaceId: string, listId: string): LoadedWorkItemForm {
  const { $api } = useNuxtApp();
  const params = { path: { workspaceId, listId } };
  const { answer, failure, reload } = useSharedAnswer(
    `workspace:${workspaceId}:list:${listId}:work-item-form`,
    () =>
      unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/lists/{listId}/work-item-form", { params }),
      ),
  );
  return { form: answer, failure, reload };
}
