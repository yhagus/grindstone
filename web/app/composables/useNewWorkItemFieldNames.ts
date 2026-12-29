/** Returns what names fields of a new work item, one after another. Of an unknown custom field, it is the key. */
export function useNewWorkItemFieldNames(
  workspaceId: string,
): (fields: readonly (keyof NewWorkItem)[]) => string {
  const { nameField } = useWorkItemFieldNames();
  const { entries: customFields } = useCustomFields(workspaceId);

  function nameNewField(field: keyof NewWorkItem): string {
    const key = field === "statusId" ? "status" : toWorkItemFieldKey(field);
    const customField = customFields.value?.find((each) => each.key === key);
    return nameField(key) ?? customField?.name ?? key;
  }

  return (fields) => fields.map(nameNewField).join(", ");
}
