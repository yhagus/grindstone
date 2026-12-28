/** Returns whether any other form has unsaved edits. */
type EditReporter = (isEdited: Ref<boolean>) => ComputedRef<boolean>;

const EDIT_REPORTER: InjectionKey<EditReporter> = Symbol("unsaved edits");

/**
 * Whether any form below the calling page has unsaved edits, for its `<LeaveConfirmation>`. The forms say
 * so with `reportUnsavedEdits()`.
 */
export function collectUnsavedEdits(): ComputedRef<boolean> {
  const reports = shallowReactive(new Set<Ref<boolean>>());
  provide(EDIT_REPORTER, (isEdited) => {
    reports.add(isEdited);
    // Without the form, there is nothing left to lose.
    onScopeDispose(() => reports.delete(isEdited));
    return computed(() => [...reports].some((other) => other !== isEdited && other.value));
  });
  return computed(() => [...reports].some((isEdited) => isEdited.value));
}

/**
 * Tells the page around the calling form whether it has unsaved edits, as long as it is there. Returns
 * whether any other form of the page has some.
 */
export function reportUnsavedEdits(isEdited: Ref<boolean>): ComputedRef<boolean> {
  return inject(EDIT_REPORTER, undefined)?.(isEdited) ?? computed(() => false);
}
