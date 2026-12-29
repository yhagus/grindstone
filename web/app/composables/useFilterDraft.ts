interface FilterDraft {
  /** The filter for `<WorkItemFilterFields>`. Changing it changes the expression. */
  draft: WritableComputedRef<FilterGroup>;
  /** The filter as the user had it when it gave this expression, so that a refusal finds its conditions. */
  findDraft(expression: WorkItemExpression | undefined): FilterGroup;
}

/**
 * Edits the filter of a larger form, whose content holds only the expression. The draft follows when the form
 * puts another expression there, for example to discard an edit.
 */
export function useFilterDraft(expression: Ref<WorkItemExpression | undefined>): FilterDraft {
  const drafts = new WeakMap<WorkItemExpression, FilterGroup>();
  const current = shallowRef(findDraft(expression.value));

  function findDraft(from: WorkItemExpression | undefined): FilterGroup {
    const known = from && drafts.get(from);
    if (known) return known;
    const started = startFilter(from);
    if (from) drafts.set(from, started);
    return started;
  }

  watch(expression, (changed) => {
    // A group without conditions gives no expression, and stays for the next one.
    if (!isSame(changed, toExpression(current.value))) current.value = findDraft(changed);
    else if (changed) drafts.set(changed, current.value);
  });

  return {
    draft: computed({
      get: () => current.value,
      set: (edited) => {
        const next = toExpression(edited);
        if (next) drafts.set(next, edited);
        current.value = edited;
        expression.value = next;
      },
    }),
    findDraft,
  };
}
