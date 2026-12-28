import { subItemMessages } from "~/messages/subItems";
import { workItemMessages } from "~/messages/workItems";

/** Names the standard fields of a work item by the keys that the API gives them. */
export function useWorkItemFieldNames(): {
  /** `undefined` for the key of a custom field. */
  nameField(key: string): string | undefined;
} {
  const messages = useMessages(workItemMessages);
  const subItemTexts = useMessages(subItemMessages);

  return {
    nameField(key) {
      const { fields } = messages.value;
      if (key === "status") return fields.status;
      if (key === "parent") return subItemTexts.value.parent.title;
      const field = Object.entries(WORK_ITEM_FIELD_KEYS).find(([, itsKey]) => itsKey === key)?.[0];
      return field && isStandardWorkItemField(field) ? fields[field] : undefined;
    },
  };
}
