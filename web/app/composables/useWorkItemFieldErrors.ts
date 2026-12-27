import { workItemMessages } from "~/messages/workItems";

interface WorkItemFieldErrors {
  /** What is wrong with each field, by its name. */
  fields: ComputedRef<Partial<Record<keyof NewWorkItem, string>>>;
  /** Whether the refusal has a text beside a field. */
  isExplained: ComputedRef<boolean>;
}

/** Explains why the API refused the values of a work item, beside the field it is about. */
export function useWorkItemFieldErrors(error: Readonly<Ref<unknown>>): WorkItemFieldErrors {
  const messages = useMessages(workItemMessages);

  const fields = computed(() => {
    // The API names an entry of a list with its place, as in `labelIds[3]`.
    const rejected = rejectedFields(error.value).map((path) => path.split(/[.[]/)[0]);
    return keepFields(messages.value.invalid, (field) => rejected.includes(field));
  });

  return { fields, isExplained: computed(() => Object.keys(fields.value).length > 0) };
}
