interface LoadedIntakeForms {
  /** By name. `undefined` until they are loaded. */
  forms: ComputedRef<readonly IntakeForm[] | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The forms stay when it gives no verdict. */
  reload(): Promise<void>;
  create(content: IntakeFormContent): Promise<IntakeForm>;
}

/**
 * The intake forms of a project that the user finds, either the archived ones or the others. Everyone who
 * calls this for the same ones shares one answer.
 */
export function useIntakeForms(
  workspaceId: string,
  projectId: string,
  isArchived = false,
): LoadedIntakeForms {
  const { $api } = useNuxtApp();
  const path = "/api/v1/workspaces/{workspaceId}/projects/{projectId}/intake-forms";
  const params = { path: { workspaceId, projectId } };
  const { answer, failure, reload } = useSharedAnswer(
    `workspace:${workspaceId}:project:${projectId}:intake-forms:${isArchived ? "archived" : "active"}`,
    () => unwrap($api.GET(path, { params: { ...params, query: { archived: isArchived } } })),
  );

  return {
    forms: answer,
    failure,
    reload,
    create: ({ name, listId, ...others }) => {
      const body = { ...toIntakeFormEdits(others), name: name.trim(), listId };
      return unwrap($api.POST(path, { params, body }));
    },
  };
}
