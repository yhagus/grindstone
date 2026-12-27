/**
 * The labels of a project, by name. They are part of `useProjectWorkItemSettings()`, which everyone who
 * calls this shares.
 */
export function useProjectLabels(
  workspaceId: string,
  projectId: string,
): Catalog<ProjectLabel, ProjectLabelContent> {
  const { $api } = useNuxtApp();
  const params = { path: { workspaceId, projectId } };
  const { settings, failure, reload, show, load } = useProjectWorkItemSettings(
    workspaceId,
    projectId,
  );

  return {
    entries: computed(() => settings.value?.labels),
    failure,
    reload,
    async show(labels) {
      if (!settings.value) return;
      // A changed name can have another place.
      const sorted = labels.toSorted((one, other) => one.name.localeCompare(other.name));
      await show({ ...settings.value, labels: sorted });
    },
    async load() {
      return (await load()).labels;
    },
    create(content) {
      return unwrap(
        $api.POST("/api/v1/workspaces/{workspaceId}/projects/{projectId}/labels", {
          params,
          body: content,
        }),
      );
    },
    change(original, edits) {
      return unwrap(
        $api.PATCH("/api/v1/workspaces/{workspaceId}/projects/{projectId}/labels/{labelId}", {
          params: { path: { workspaceId, projectId, labelId: original.id } },
          body: { ...edits, updatedAt: original.updatedAt },
        }),
      );
    },
    async remove(labelId) {
      await unwrap(
        $api.DELETE("/api/v1/workspaces/{workspaceId}/projects/{projectId}/labels/{labelId}", {
          params: { path: { workspaceId, projectId, labelId } },
        }),
      );
    },
    blank: { name: "", color: FIRST_COLOR },
    readContent: ({ name, color }) => ({ name, color }),
    most: MOST_PROJECT_LABELS,
    refusals: { changed: "LABEL_CHANGED", nameTaken: "LABEL_NAME_TAKEN" },
  };
}
