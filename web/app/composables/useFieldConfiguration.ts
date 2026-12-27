interface LoadedFieldConfiguration {
  /** `undefined` until it is loaded. */
  configuration: ComputedRef<FieldConfiguration | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The configuration stays when it gives no verdict. */
  reload(): Promise<void>;
  /** Shows the configuration as a change left it. */
  show(current: FieldConfiguration): Promise<void>;
  /** Asks the API without showing the answer. */
  load(): Promise<FieldConfiguration>;
  /** Replaces all that the place itself decides. `revision` is that of the state the edit started from. */
  replace(revision: string, fields: StoredActivation[]): Promise<FieldConfiguration>;
}

/**
 * The custom fields that count in a project or list, for everybody who reaches it. Everyone who calls
 * this for the same place shares one answer. Fields that the user may not view are not in it.
 */
export function useFieldConfiguration(
  workspaceId: string,
  place: MaybeRefOrGetter<FieldPlace>,
): LoadedFieldConfiguration {
  const { $api } = useNuxtApp();

  function nameParameters() {
    const { kind, id } = toValue(place);
    return {
      kind,
      ofProject: { params: { path: { workspaceId, projectId: id } } },
      ofList: { params: { path: { workspaceId, listId: id } } },
    };
  }

  function load(): Promise<FieldConfiguration> {
    const { kind, ofProject, ofList } = nameParameters();
    return kind === "project"
      ? unwrap($api.GET("/api/v1/workspaces/{workspaceId}/projects/{projectId}/fields", ofProject))
      : unwrap($api.GET("/api/v1/workspaces/{workspaceId}/lists/{listId}/fields", ofList));
  }

  const { answer, failure, reload, show } = useSharedAnswer(() => {
    const { kind, id } = toValue(place);
    return `workspace:${workspaceId}:${kind}:${id}:fields`;
  }, load);

  return {
    configuration: answer,
    failure,
    reload,
    show,
    load,
    replace(revision, fields) {
      const { kind, ofProject, ofList } = nameParameters();
      const body = { revision, fields };
      return kind === "project"
        ? unwrap(
            $api.PUT("/api/v1/workspaces/{workspaceId}/projects/{projectId}/fields", {
              ...ofProject,
              body,
            }),
          )
        : unwrap(
            $api.PUT("/api/v1/workspaces/{workspaceId}/lists/{listId}/fields", { ...ofList, body }),
          );
    },
  };
}
