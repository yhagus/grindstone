import { workItemFilterMessages } from "~/messages/workItemFilters";
import { workItemMessages } from "~/messages/workItems";
import { workItemViewMessages } from "~/messages/workItemViews";

/** The work items with one value of the field that groups them. */
export interface WorkItemGroup extends WorkItemPart {
  name: string;
  color?: string;
  /** Only in groups by status. */
  status?: WorkItem["status"];
}

type GroupLook = Omit<WorkItemGroup, keyof WorkItemPart>;

/**
 * Names the groups by the field `key`, which stays the same. The API gives only values. Some of them can be
 * unknown to the user, such as a former member, whom the work items of the group may still name.
 */
export function useGroupNames(
  workspaceId: string,
  place: QueryPlace,
  key: string,
  readValues: () => readonly string[],
): (value: string, items: readonly WorkItem[]) => GroupLook {
  const messages = useMessages(workItemViewMessages);
  const itemTexts = useMessages(workItemMessages);
  const filterTexts = useMessages(workItemFilterMessages);
  const { formatCalendarDate } = useDates();
  const standard: QueryField | undefined = STANDARD_QUERY_FIELDS.find((field) => field.key === key);
  const { entries: customFields } = useCustomFields(workspaceId);
  const field = computed(() => {
    const custom = customFields.value?.find((defined) => defined.key === key);
    return standard ?? (custom && toCustomQueryField(custom));
  });

  const hasChoices = standard?.kind === "choice" || standard?.kind === "person";
  const known = hasChoices ? useQueryFieldChoices(workspaceId, place, standard) : undefined;
  // Which kind a custom field has is known only later.
  const people = standard ? undefined : useAssignablePeople(workspaceId, () => undefined);
  const { nameReference } = useWorkItemReferences(workspaceId, () =>
    field.value?.kind === "work_item" && !standard ? readValues().filter(Boolean) : [],
  );

  const looks = computed(() => {
    const options = field.value?.custom?.config.options ?? [];
    const found = new Map<string, GroupLook>(options.map((option) => [option.id, option]));
    for (const { id, name } of people?.people.value ?? []) found.set(id, { name });
    const choices = known?.choices.value ?? [];
    for (const { value, name, place: where, color, status } of choices) {
      // The place matters only where two have the same name, such as statuses of two workflows.
      const isShared =
        where && choices.some((other) => other.value !== value && other.name === name);
      const fullName = isShared ? filterTexts.value.valueIn(name, where) : name;
      found.set(value, { name: fullName, color, status });
    }
    return found;
  });

  return (value, items) => {
    if (value === "") return { name: messages.value.groupBy.noValue };
    const look = looks.value.get(value);
    if (look) return { name: look.name, color: look.color, status: look.status };
    switch (field.value?.kind) {
      case "flag":
        return { name: value === "true" ? filterTexts.value.yes : filterTexts.value.no };
      case "date":
        return { name: formatCalendarDate(value) };
      case "work_item":
        if (field.value.custom) return { name: nameReference(value) };
    }
    return findLook(key, value, items) ?? { name: itemTexts.value.unnamed };
  };
}

/** What the work items themselves say about a value of a standard field. */
function findLook(key: string, value: string, items: readonly WorkItem[]): GroupLook | undefined {
  for (const item of items) {
    if (key === "status" && item.statusId === value) {
      return { name: item.status.name, color: item.status.color, status: item.status };
    }
    if (key === "parent" && item.parent?.id === value) {
      const name = nameParent(item);
      return name ? { name } : undefined;
    }
    if (key === "estimate" && item.estimateId === value) return { name: item.estimateLabel ?? "" };
    const plan = [...(item.cycles ?? []), ...(item.modules ?? [])].find(({ id }) => id === value);
    if (plan) return { name: plan.name };
    const people = [...(item.assignees ?? []), ...(item.createdBy ? [item.createdBy] : [])];
    const person = people.find(({ id }) => id === value);
    if (person) return { name: person.name };
  }
  return undefined;
}
