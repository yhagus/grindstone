import { cycleMessages } from "~/messages/cycles";
import { moduleMessages } from "~/messages/modules";
import { subItemMessages } from "~/messages/subItems";
import { workItemFilterMessages } from "~/messages/workItemFilters";
import { workItemMessages } from "~/messages/workItems";

/** Names what every work item has by the keys that the API gives it. Every other place asks here. */
export function useWorkItemFieldNames(): {
  /** `undefined` for the key of a custom field. */
  nameField(key: string): string | undefined;
  /** Also names those by which work items can only be found. The key itself for a custom field. */
  nameStandardField(key: string): string;
} {
  const messages = useMessages(workItemMessages);
  const cycleTexts = useMessages(cycleMessages);
  const moduleTexts = useMessages(moduleMessages);
  const subItemTexts = useMessages(subItemMessages);
  const filterTexts = useMessages(workItemFilterMessages);

  function nameField(key: string): string | undefined {
    const { fields, history } = messages.value;
    switch (key) {
      case "status":
        return fields.status;
      case "cycles":
        return cycleTexts.value.title;
      case "modules":
        return moduleTexts.value.title;
      case "parent":
        return subItemTexts.value.parent.title;
      case "sub_items":
        return subItemTexts.value.title;
      case "list":
      case "project":
      case "key":
        return history.places[key];
    }
    const field = Object.entries(WORK_ITEM_FIELD_KEYS).find(([, itsKey]) => itsKey === key)?.[0];
    return field && isStandardWorkItemField(field) ? fields[field] : undefined;
  }

  function nameStandardField(key: string): string {
    const { createdBy, createdAt, updatedAt } = messages.value.details;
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

  return { nameField, nameStandardField };
}
