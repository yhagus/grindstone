/** A custom field of an existing work item. */
export interface WorkItemCustomField {
  field: CustomField;
  /** Whether the list uses the field. Otherwise its value can only be removed. */
  isEnabled: boolean;
  isRequired: boolean;
}

interface WorkItemCustomFields {
  /** Those that the user may view, in the order of the list. `undefined` until they are loaded. */
  fields: ComputedRef<WorkItemCustomField[] | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  reload(): Promise<void>;
}

/** The custom fields that the work item has, with what its list says about them. */
export function useWorkItemCustomFields(
  workspaceId: string,
  readItem: () => WorkItem,
): WorkItemCustomFields {
  const ofList = useFieldConfiguration(workspaceId, () => ({
    kind: "list",
    id: readItem().listId,
  }));
  const definitions = useCustomFields(workspaceId);

  const fields = computed(() => {
    const { configuration } = ofList;
    if (!configuration.value || !definitions.entries.value) return undefined;
    const keys = Object.keys(readItem().customFields ?? {});
    const enabled = configuration.value.fields
      .filter(({ field, isEnabled }) => isEnabled && keys.includes(field.key))
      .map(({ field, isRequired }) => ({ field, isRequired, isEnabled: true }));
    const enabledKeys = enabled.map(({ field }) => field.key);
    const others = definitions.entries.value
      .filter(({ key }) => keys.includes(key) && !enabledKeys.includes(key))
      .map((field) => ({ field, isRequired: false, isEnabled: false }));
    return [...enabled, ...others];
  });

  async function reload(): Promise<void> {
    await Promise.all([ofList.reload(), definitions.reload()]);
  }

  // The list can have got another field, or lost one, since its fields were loaded.
  watch(
    () => Object.keys(readItem().customFields ?? {}).join(),
    () => void reload(),
  );
  onScopeDispose(onTabReturn(() => void reload()));
  useLiveReload(workspaceId, reload, { requests: 2 });

  return {
    fields,
    failure: computed(() => ofList.failure.value ?? definitions.failure.value),
    reload,
  };
}
