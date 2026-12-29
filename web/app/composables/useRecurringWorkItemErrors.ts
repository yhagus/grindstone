import { recurringWorkItemMessages } from "~/messages/recurringWorkItems";

/** What is wrong with each field of the form. */
export type RecurringWorkItemFieldErrors = Partial<Record<RecurringWorkItemField, string>>;

/** Explains why the API refused a schedule, beside the field it is about. */
export function useRecurringWorkItemErrors(error: Readonly<Ref<unknown>>): {
  fields: ComputedRef<RecurringWorkItemFieldErrors>;
  /** What concerns no single field, and what to do about the values of the work items. */
  problem: ComputedRef<string | undefined>;
} {
  const messages = useMessages(recurringWorkItemMessages);
  const { describeRefusal } = useRecurringWorkItemRefusals();

  const fields = computed<RecurringWorkItemFieldErrors>(() => {
    // The API names an entry of a list with its place, as in `recurrence.weekdays[0]`.
    const rejected = rejectedFields(error.value).map((path) => path.split("[")[0]);
    return keepFields(messages.value.invalid, (field) => rejected.includes(field));
  });
  const problem = computed(() => {
    if (!error.value) return undefined;
    if (refusesValues(error.value)) return messages.value.refused.values;
    return Object.keys(fields.value).length > 0 ? undefined : describeRefusal(error.value);
  });

  return { fields, problem };
}
