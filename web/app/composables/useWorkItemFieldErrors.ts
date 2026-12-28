import { customFieldMessages } from "~/messages/customFields";
import { workItemMessages } from "~/messages/workItems";

interface WorkItemFieldErrors {
  /** What is wrong with each standard field, by its name. */
  fields: ComputedRef<Partial<Record<StandardWorkItemField | "statusId", string>>>;
  /** Whether the refusal has a text beside a standard field. */
  isExplained: ComputedRef<boolean>;
  /** The keys of the custom fields whose values were refused. */
  customFieldKeys: ComputedRef<readonly string[]>;
  /** What is wrong with the value of a custom field, if the API refused it. */
  explainCustomField(field: CustomField): string | undefined;
}

/**
 * Explains why the API refused the values of a work item, beside the field it is about. `readValues` gives
 * the current ones, where there are custom fields. `prefix` is what the API puts before the names of the
 * fields, where they are part of something else such as a template.
 */
export function useWorkItemFieldErrors(
  error: Readonly<Ref<unknown>>,
  readValues: () => WorkItemEdits = () => ({}),
  prefix = "",
): WorkItemFieldErrors {
  const messages = useMessages(workItemMessages);
  const customFieldTexts = useMessages(customFieldMessages);
  const { describeInvalidValue } = useCustomFieldTexts();

  /** The user can change the values while the explanation of the refused ones still stands. */
  const refusedValues = shallowRef<WorkItemEdits>({});
  watch(error, () => {
    refusedValues.value = readValues();
  });

  // The API names an entry of a list with its place, as in `labelIds[3]`.
  const rejected = computed(() =>
    rejectedFields(error.value)
      .filter((path) => path.startsWith(prefix))
      .map((path) => path.slice(prefix.length).split(/[.[]/)),
  );
  const fields = computed(() => {
    const names = rejected.value.map(([name]) => name);
    return keepFields(messages.value.invalid, (field) => names.includes(field));
  });
  const customFieldKeys = computed(() =>
    rejected.value.flatMap(([name, key]) => (name === "customFields" && key ? [key] : [])),
  );

  return {
    fields,
    isExplained: computed(() => Object.keys(fields.value).length > 0),
    customFieldKeys,
    explainCustomField(field) {
      if (!customFieldKeys.value.includes(field.key)) return undefined;
      const value = refusedValues.value[toCustomFieldPath(field.key)] ?? null;
      return value === null ? customFieldTexts.value.value.missing : describeInvalidValue(field);
    },
  };
}
