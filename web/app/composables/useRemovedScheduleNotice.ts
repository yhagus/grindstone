/** What the page of a schedule says once that is deleted. The list, to which the user then goes, reads it out. */
export function useRemovedScheduleNotice(): Ref<string> {
  return useState("removed-schedule-notice", () => "");
}
