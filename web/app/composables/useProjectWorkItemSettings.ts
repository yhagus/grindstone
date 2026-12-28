interface LoadedProjectWorkItemSettings {
  /** `undefined` until they are loaded. */
  settings: ComputedRef<ProjectWorkItemSettings | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The settings stay when it gives no verdict. */
  reload(): Promise<void>;
  /** Shows the settings as a change left them. */
  show(current: ProjectWorkItemSettings): Promise<void>;
  /** Asks the API without showing the answer. */
  load(): Promise<ProjectWorkItemSettings>;
  /** Offers the types `typeIds` in the project, or every type without them. */
  selectTypes(updatedAt: string, typeIds: string[] | undefined): Promise<ProjectWorkItemSettings>;
  /** Lets the project estimate with the scale `scaleId`, or not at all with an empty one. */
  selectScale(updatedAt: string, scaleId: string): Promise<ProjectWorkItemSettings>;
}

/**
 * The types, priorities, labels and estimation scale that a project offers its work items, for everybody who can open the
 * project. Everyone who calls this for the same project shares one answer. `useProjectLabels()` changes
 * the labels in it.
 */
export function useProjectWorkItemSettings(
  workspaceId: string,
  projectId: string,
): LoadedProjectWorkItemSettings {
  const { $api } = useNuxtApp();
  const params = { path: { workspaceId, projectId } };

  function load(): Promise<ProjectWorkItemSettings> {
    return unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/projects/{projectId}/work-item-settings", {
        params,
      }),
    );
  }

  const { answer, failure, reload, show } = useSharedAnswer(
    `workspace:${workspaceId}:project:${projectId}:work-item-settings`,
    load,
  );

  return {
    settings: answer,
    failure,
    reload,
    show,
    load,
    selectTypes(updatedAt, typeIds) {
      return unwrap(
        $api.PUT("/api/v1/workspaces/{workspaceId}/projects/{projectId}/work-item-types", {
          params,
          body: { updatedAt, restricted: typeIds !== undefined, typeIds },
        }),
      );
    },
    selectScale(updatedAt, scaleId) {
      return unwrap(
        $api.PUT("/api/v1/workspaces/{workspaceId}/projects/{projectId}/estimation", {
          params,
          body: { updatedAt, scaleId },
        }),
      );
    },
  };
}
