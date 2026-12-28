interface DeadlineTexts {
  until: (date: string) => string;
  untilLoading: string;
  untilUnknown: string;
}

/** Says until when something that goes to the Trash now can come back, in the words of `readTexts`. */
export function useTrashDeadline(
  workspaceId: string,
  readTexts: () => DeadlineTexts,
): ComputedRef<string> {
  const { formatDate } = useDates();
  const { data: settings, error } = useTrashSettings(workspaceId);

  return computed(() => {
    const { until, untilLoading, untilUnknown } = readTexts();
    if (settings.value) return until(formatDate(findPurgeDate(settings.value.retentionDays)));
    return error.value ? untilUnknown : untilLoading;
  });
}
