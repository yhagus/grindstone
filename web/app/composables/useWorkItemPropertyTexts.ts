import { statusCategoryMessages } from "~/messages/statusCategories";
import { workItemMessages } from "~/messages/workItems";

/** Writes the value of a custom field for reading. */
export type DescribeCustomValue = (
  field: CustomField,
  value: CustomFieldValue,
) => string | undefined;

/** The names behind the IDs in work items, as far as they are loaded. */
interface KnownNames {
  /** Of types and priorities. */
  catalog: Readonly<Ref<ReadonlyMap<string, { name: string }>>>;
  labels: Readonly<Ref<ReadonlyMap<string, FieldChoice>>>;
  /** `undefined` for a list or project that the user cannot open. */
  findPlaceName(id: string): string | undefined;
  describeCustomValue: Readonly<Ref<DescribeCustomValue>>;
}

interface WorkItemPropertyTexts {
  /** The custom fields of the workspace. `undefined` until they are loaded. */
  customFields: ComputedRef<readonly CustomField[] | undefined>;
  nameProperty(key: string): string;
  describeProperty(item: WorkItem, key: string): string | undefined;
}

/** Writes the properties of work items for reading, for every layout. */
export function useWorkItemPropertyTexts(
  workspaceId: string,
  { catalog, labels, findPlaceName, describeCustomValue }: KnownNames,
): WorkItemPropertyTexts {
  const messages = useMessages(workItemMessages);
  const statusTexts = useMessages(statusCategoryMessages);
  const { formatCalendarDate, formatDate, formatDateTime } = useDates();
  const { fields } = useWorkItemQueryFields(workspaceId);

  const fieldsByKey = computed(
    () => new Map(fields.value?.map((field): [string, NamedQueryField] => [field.key, field])),
  );
  const customFields = computed(() => fields.value?.flatMap(({ custom }) => custom ?? []));

  function describeStandard(item: WorkItem, key: ListedProperty): string | undefined {
    switch (key) {
      case "status":
        return item.status.name;
      case "status.effect":
        return statusTexts.value.effects[item.status.effect];
      case "type":
        return catalog.value.get(item.typeId ?? "")?.name;
      case "priority":
        return catalog.value.get(item.priorityId ?? "")?.name;
      case "assignees":
        return item.assignees?.map(({ name }) => name).join(", ");
      case "primary_assignee":
        return item.assignees?.find(({ isPrimary }) => isPrimary)?.name;
      case "labels":
        return item.labelIds?.flatMap((id) => labels.value.get(id)?.name ?? []).join(", ");
      case "estimate":
        return item.estimateLabel;
      case "cycles":
        return item.cycles?.map(({ name }) => name).join(", ");
      case "modules":
        return item.modules?.map(({ name }) => name).join(", ");
      case "start_date":
        return item.startDate && formatCalendarDate(item.startDate);
      case "due_date":
        return item.dueDate && formatCalendarDate(item.dueDate);
      case "review_link":
        return item.reviewLink;
      case "project":
        return findPlaceName(item.projectId);
      case "list":
        return findPlaceName(item.listId);
      case "parent":
        return nameParent(item) ?? (item.parent && messages.value.list.hiddenParent);
      case "created_by":
        return item.createdBy?.name;
      case "created_at":
        return formatDate(item.createdAt);
      case "updated_at":
        return formatDateTime(item.updatedAt);
    }
  }

  return {
    customFields,
    nameProperty: (key) => fieldsByKey.value.get(key)?.name ?? key,
    describeProperty(item, key) {
      if (isListedProperty(key)) return describeStandard(item, key) || undefined;
      const field = fieldsByKey.value.get(key)?.custom;
      const value = readFieldValue(item.customFields?.[key] ?? null);
      return (field && describeCustomValue.value(field, value)) || undefined;
    },
  };
}
