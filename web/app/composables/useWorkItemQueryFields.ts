import { workItemFilterMessages } from "~/messages/workItemFilters";
import { workItemMessages } from "~/messages/workItems";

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
  const filterTexts = useMessages(workItemFilterMessages);
  const itemTexts = useMessages(workItemMessages);
  const { nameField } = useWorkItemFieldNames();
  const { entries: customFields, failure, reload } = useCustomFields(workspaceId);

  function nameStandardField(key: StandardQueryFieldKey): string {
    const { createdBy, createdAt, updatedAt } = itemTexts.value.details;
    switch (key) {
      case "status.effect":
        return filterTexts.value.statusEffect;
      case "created_by":
        return createdBy;
      case "created_at":
        return createdAt;
      case "updated_at":
        return updatedAt;
      default:
        return nameField(key) ?? key;
    }
  }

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
