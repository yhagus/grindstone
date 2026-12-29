interface LoadedRecurringWorkItem {
  /** `undefined` until it is loaded. */
  schedule: ComputedRef<RecurringWorkItem | undefined>;
  /** Nothing is there for this user. Whether the schedule exists stays unknown. */
  isUnavailable: ComputedRef<boolean>;
  /** Why the API could not be asked, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The schedule stays when it gives no verdict. */
  reload(): Promise<void>;
  /** Shows the schedule as a change left it. */
  show(current: RecurringWorkItem): Promise<void>;
}

/** The schedule with the ID. Everyone who calls this for the same one shares the answer. */
export function useRecurringWorkItem(
  workspaceId: string,
  scheduleId: string,
): LoadedRecurringWorkItem {
  const { load } = useRecurringWorkItemRequests(workspaceId);
  const { answer, failure, reload, show } = useSharedAnswer(
    `workspace:${workspaceId}:recurring-work-item:${scheduleId}`,
    () => load(scheduleId),
  );
  const isUnavailable = computed(
    () => isUnavailableAddress(failure.value) || isRefusal(failure.value, "AUTH_FORBIDDEN"),
  );

  return {
    schedule: answer,
    isUnavailable,
    failure: computed(() => (isUnavailable.value ? undefined : failure.value)),
    reload,
    show,
  };
}
