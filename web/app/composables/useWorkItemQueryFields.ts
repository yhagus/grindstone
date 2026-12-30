export interface NamedQueryField extends QueryField {
  name: string;
}

interface QueryFields {
  /** The standard ones first, then the custom ones by name. `undefined` until they are loaded. */
  fields: ComputedRef<readonly NamedQueryField[] | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  reload(): Promise<void>;
}

/**
 * Every field by which the work items of the workspace can be filtered or sorted. The user may not view some
 * of them, which only the API knows. It then refuses them like a field that does not exist.
 */
export function useWorkItemQueryFields(workspaceId: string): QueryFields {
  const { nameStandardField } = useWorkItemFieldNames();
  const { entries: customFields, failure, reload } = useCustomFields(workspaceId);

  return {
    fields: computed(
      () =>
        customFields.value && [
          ...STANDARD_QUERY_FIELDS.map((field) => ({
            ...field,
            name: nameStandardField(field.key),
          })),
          ...customFields.value.map((custom) => ({
            ...toCustomQueryField(custom),
            name: custom.name,
          })),
        ],
    ),
    failure,
    reload,
  };
}
