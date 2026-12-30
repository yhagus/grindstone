import { workItemMessages } from "~/messages/workItems";

/**
 * Returns a function that explains a refusal for custom fields that the list requires and the user may not fill
 * in, or not even view. `refusedKeys` are those of the refused fields. It returns `undefined` for other refusals.
 */
export function useMissingFieldTexts(): (
  refusal: unknown,
  form: WorkItemForm,
  refusedKeys: readonly string[],
) => string | undefined {
  const messages = useMessages(workItemMessages);

  return (refusal, form, refusedKeys) => {
    const { requiredFields, hiddenFields } = messages.value.create;
    const isAnyHidden =
      rejectedFields(refusal).includes("customFields") ||
      refusedKeys.some((key) => !form.fields.some(({ field }) => field.key === key));
    if (isAnyHidden) return hiddenFields;
    const missing = form.fields.filter(
      ({ field }) =>
        refusedKeys.includes(field.key) && !canSetInForm(form, toCustomFieldPath(field.key)),
    );
    if (missing.length === 0) return undefined;
    return requiredFields(missing.map(({ field }) => field.name).join(", "));
  };
}
