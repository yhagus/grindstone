/**
 * The custom fields that a workspace defines, by name, which every member may read. Everyone who calls
 * this for the same workspace shares one answer.
 */
export function useCustomFields(workspaceId: string): Catalog<CustomField, CustomFieldContent> {
  const { $api } = useNuxtApp();
  const params = { path: { workspaceId } };

  function load(): Promise<CustomField[]> {
    return unwrap($api.GET("/api/v1/workspaces/{workspaceId}/custom-fields", { params }));
  }

  const { answer, failure, reload, show } = useSharedAnswer(
    `workspace:${workspaceId}:custom-fields`,
    load,
  );

  return {
    entries: answer,
    failure,
    reload,
    // A changed name can have another place.
    show: (fields) => show(sortByName(fields)),
    load,
    create(content) {
      const { key, name, description, type } = content;
      const body = { key, name, description, type, config: toFieldConfig(content) };
      return unwrap($api.POST("/api/v1/workspaces/{workspaceId}/custom-fields", { params, body }));
    },
    change(original, edits) {
      const { name, description, options, currency, decimals, min, max } = edits;
      const isConfigEdited = [options, currency, decimals, min, max].some(
        (part) => part !== undefined,
      );
      // The API replaces the whole configuration.
      const config = isConfigEdited
        ? toFieldConfig({ ...readCustomFieldContent(original), ...edits })
        : undefined;
      return unwrap(
        $api.PATCH("/api/v1/workspaces/{workspaceId}/custom-fields/{fieldId}", {
          params: { path: { workspaceId, fieldId: original.id } },
          body: { updatedAt: original.updatedAt, name, description, config },
        }),
      );
    },
    async remove(fieldId) {
      await unwrap(
        $api.DELETE("/api/v1/workspaces/{workspaceId}/custom-fields/{fieldId}", {
          params: { path: { workspaceId, fieldId } },
        }),
      );
    },
    blank: BLANK_CUSTOM_FIELD,
    readContent: readCustomFieldContent,
    most: MOST_CUSTOM_FIELDS,
    rebase: rebaseCustomField,
    refusals: { changed: "CUSTOM_FIELD_CHANGED", inUse: "CUSTOM_FIELD_IN_USE" },
  };
}
