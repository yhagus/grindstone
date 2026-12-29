interface OfferedPageTemplates {
  /** By name. `undefined` until they are loaded. */
  templates: ComputedRef<PageTemplate[] | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  reload(): Promise<void>;
}

/** The templates that a new page in the place of `readPlace` can start with. Without a place, there are none. */
export function useOfferedPageTemplates(
  workspaceId: string,
  readPlace: () => TreeEntry | undefined,
): OfferedPageTemplates {
  const { $api } = useNuxtApp();
  const { answer, failure, reload } = useSharedAnswer(
    () => `workspace:${workspaceId}:place:${readPlace()?.id ?? "none"}:page-templates`,
    async (): Promise<{ placeId: string | undefined; templates: PageTemplate[] }> => {
      const place = readPlace();
      if (!place) return { placeId: undefined, templates: [] };
      const params = { path: { workspaceId }, query: toPagePlace(place) };
      const templates = await unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/page-templates", { params }),
      );
      return { placeId: place.id, templates };
    },
  );

  return {
    // The answer for the previous place stays until the next one arrives.
    templates: computed(() =>
      answer.value?.placeId === readPlace()?.id ? answer.value?.templates : undefined,
    ),
    failure,
    reload,
  };
}

/** Adds a template to a project, or to the whole workspace without a `projectId`. */
export function usePageTemplateCreation(
  workspaceId: string,
): (projectId: string, content: PageTemplateContent) => Promise<PageTemplate> {
  const { $api } = useNuxtApp();
  return (projectId, { name, description, pageId }) => {
    const body = { projectId, name, description, pageId: pageId || undefined };
    return unwrap(
      $api.POST("/api/v1/workspaces/{workspaceId}/page-templates", {
        params: { path: { workspaceId } },
        body,
      }),
    );
  };
}

/**
 * The page templates of a project, or of the whole workspace without one, for those who manage them. Everybody
 * else gets none.
 */
export function usePageTemplates(
  workspaceId: string,
  projectId = "",
): Catalog<PageTemplate, PageTemplateContent> {
  const { $api } = useNuxtApp();
  const createTemplate = usePageTemplateCreation(workspaceId);

  async function load(): Promise<PageTemplate[]> {
    const managed = await unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/page-templates", {
        params: { path: { workspaceId } },
      }),
    );
    return managed.filter((template) => template.projectId === projectId);
  }

  const { answer, failure, reload, show } = useSharedAnswer(
    `workspace:${workspaceId}:managed-page-templates:${projectId}`,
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
    create: (content) => createTemplate(projectId, content),
    change(original, { name, description, pageId }) {
      return unwrap(
        $api.PATCH("/api/v1/workspaces/{workspaceId}/page-templates/{templateId}", {
          params: { path: { workspaceId, templateId: original.id } },
          body: { updatedAt: original.updatedAt, name, description, pageId: pageId || undefined },
        }),
      );
    },
    async remove(templateId) {
      await unwrap(
        $api.DELETE("/api/v1/workspaces/{workspaceId}/page-templates/{templateId}", {
          params: { path: { workspaceId, templateId } },
        }),
      );
    },
    blank: { name: "", description: "", pageId: "" },
    readContent: readPageTemplate,
    most: MOST_PAGE_TEMPLATES,
    refusals: { changed: "PAGE_TEMPLATE_CHANGED" },
  };
}
