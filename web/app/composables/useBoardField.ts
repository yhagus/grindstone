interface BoardField {
  /** `undefined` for a custom field until it is loaded, and for one that is gone. */
  field: ComputedRef<QueryField | undefined>;
  /** The values that have a column even without work items. An empty one stands for no value. */
  expectedValues: ComputedRef<readonly string[]>;
}

/** The field with the key, which stays the same, and the columns of a Board that is grouped by it. */
export function useBoardField(workspaceId: string, place: QueryPlace, key: string): BoardField {
  const { statuses } = useWorkItemContext();
  const { entries: customFields } = useCustomFields(workspaceId);
  const standard: QueryField | undefined = STANDARD_QUERY_FIELDS.find((field) => field.key === key);
  const field = computed(() => {
    const custom = customFields.value?.find((defined) => defined.key === key);
    return standard ?? (custom && toCustomQueryField(custom));
  });
  // People, labels and dates can be many, so only those with work items have a column.
  const catalog =
    standard && ["status", "priority", "type", "estimate"].includes(key)
      ? useQueryFieldChoices(workspaceId, place, standard).choices
      : undefined;

  const expectedValues = computed((): readonly string[] => {
    if (key === "status" && place.listId) return statuses.value.map(({ id }) => id);
    // Statuses of several workflows name theirs, and estimates of several scales too. All of them together would
    // be too many.
    const isOneSource = catalog?.value?.every((choice) => choice.place === undefined);
    const offered = isOneSource || key === "priority" || key === "type" ? catalog?.value : [];
    if (key === "status") return offered?.map(({ value }) => value) ?? [];
    const { value: known } = field;
    if (!known) return [];
    const options = known.custom?.config.options.map(({ id }) => id) ?? [];
    const flags = known.kind === "flag" ? ["true", "false"] : [];
    const none = toColumnValues(known, "") ? [""] : [];
    return [...(offered?.map(({ value }) => value) ?? []), ...options, ...flags, ...none];
  });
  return { field, expectedValues };
}
