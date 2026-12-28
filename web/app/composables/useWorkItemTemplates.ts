interface OfferedTemplates {
  /** By name. `undefined` until they are loaded. */
  templates: ComputedRef<WorkItemTemplate[] | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  reload(): Promise<void>;
}

/** The templates that the list with the ID of `readListId` offers. Without one, there are none. */
export function useOfferedTemplates(
  workspaceId: string,
  readListId: () => string | undefined,
): OfferedTemplates {
  const { $api } = useNuxtApp();
  const { answer, failure, reload } = useSharedAnswer(
    () => `workspace:${workspaceId}:list:${readListId() ?? "none"}:work-item-templates`,
    async (): Promise<{ listId: string | undefined; templates: WorkItemTemplate[] }> => {
      const listId = readListId();
      if (!listId) return { listId, templates: [] };
      const params = { path: { workspaceId }, query: { listId } };
      const templates = await unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/work-item-templates", { params }),
      );
      return { listId, templates };
    },
  );

  return {
    // The answer for the previous list stays until the next one arrives.
    templates: computed(() =>
      answer.value?.listId === readListId() ? answer.value?.templates : undefined,
    ),
    failure,
    reload,
  };
}

/**
 * The templates of a project, or of the whole workspace without one, for those who manage them. Everybody
 * else gets none.
 */
export function useWorkItemTemplates(
  workspaceId: string,
  projectId = "",
): Catalog<WorkItemTemplate, WorkItemTemplateContent> {
  const { $api } = useNuxtApp();
  const params = { path: { workspaceId } };

  async function load(): Promise<WorkItemTemplate[]> {
    const managed = await unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/work-item-templates", { params }),
    );
    return managed.filter((template) => template.projectId === projectId);
  }

  const { answer, failure, reload, show } = useSharedAnswer(
    `workspace:${workspaceId}:managed-work-item-templates:${projectId}`,
    load,
  );

  return {
    entries: answer,
    failure,
    reload,
    // A changed name can have another place.
    show: (templates) =>
      show(templates.toSorted((one, other) => one.name.localeCompare(other.name))),
    load,
    create({ name, description, values }) {
      const body = { projectId, name, description, values: toSavedValues(values) };
      return unwrap(
        $api.POST("/api/v1/workspaces/{workspaceId}/work-item-templates", { params, body }),
      );
    },
    change(original, { name, description, values }) {
      return unwrap(
        $api.PATCH("/api/v1/workspaces/{workspaceId}/work-item-templates/{templateId}", {
          params: { path: { workspaceId, templateId: original.id } },
          body: {
            updatedAt: original.updatedAt,
            name,
            description,
            // They replace all former ones.
            values: values && toSavedValues(values),
          },
        }),
      );
    },
    async remove(templateId) {
      await unwrap(
        $api.DELETE("/api/v1/workspaces/{workspaceId}/work-item-templates/{templateId}", {
          params: { path: { workspaceId, templateId } },
        }),
      );
    },
    blank: { name: "", description: "", values: {} },
    readContent: readTemplateContent,
    most: MOST_WORK_ITEM_TEMPLATES,
    rebase: rebaseTemplate,
    refusals: { changed: "WORK_ITEM_TEMPLATE_CHANGED" },
  };
}
