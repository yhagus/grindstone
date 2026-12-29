/** The field `status`, as far as its choices depend on it. */
const STATUS_FIELD: QueryField = {
  key: "status",
  kind: "choice",
  canBeEmpty: false,
  canSort: true,
  canGroup: true,
};

/**
 * The names of the statuses in the lists of a place, by their IDs. They are those that an automation rule there
 * can wait for.
 */
export function useAutomationStatuses(workspaceId: string, place: AutomationRulePlace) {
  const { options, failure, reload } = useQueryFieldChoices(
    workspaceId,
    toBranch(place),
    STATUS_FIELD,
  );
  return { statuses: options, failure, reload };
}
