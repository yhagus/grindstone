<script setup lang="ts">
import { subItemMessages } from "~/messages/subItems";
import { workItemMessages } from "~/messages/workItems";

/**
 * Shows everything that the user entered for a sub-item that they may no longer create, until they discard
 * it. The form that knew the choices is gone, so their names come from elsewhere.
 */
const props = defineProps<{
  workspaceId: string;
  /** The work item that would be the parent. */
  parent: WorkItem;
  /** The list that the user chose for the sub-item. */
  listId: string;
  entered: Partial<NewWorkItem>;
}>();
const emit = defineEmits<{ discard: [] }>();

const messages = useMessages(subItemMessages);
const itemTexts = useMessages(workItemMessages);
const { nameField } = useWorkItemFieldNames();
const { formatCalendarDate } = useDates();
const describeFieldValue = useFieldValueTexts(props.workspaceId);
const { entries: customFields } = useCustomFields(props.workspaceId);
const { data: members } = useWorkspaceMembers(props.workspaceId);
// Every list of a project offers the same types, estimates and labels.
const { nameChoice } = useWorkItemChoices(props.workspaceId, () => props.parent);
const { effective } = useListWorkflow(props.workspaceId, () => ({
  id: props.listId,
  updatedAt: "",
}));

const enteredCustomFields = computed(() =>
  (customFields.value ?? []).flatMap((field) => {
    const value = props.entered[toCustomFieldPath(field.key)];
    return value === undefined ? [] : [{ field, value }];
  }),
);
const { nameReference } = useWorkItemReferences(props.workspaceId, () =>
  enteredCustomFields.value.flatMap(({ field, value }) =>
    field.type === "work_items" ? listValueIds(value) : [],
  ),
);

const input = computed(() => {
  const { title, description, startDate, dueDate, reviewLink } = props.entered;
  const { statusId, typeId, priorityId, estimateId, labelIds } = props.entered;
  const { assignees, primaryAssigneeId } = props.entered;
  const texts: Record<string, string | undefined> = {
    title,
    status: statusId && nameStatus(statusId),
    type: typeId && nameChoice(typeId),
    priority: priorityId && nameChoice(priorityId),
    estimate: estimateId && nameChoice(estimateId),
    description,
    assignees: assignees?.map(namePerson).join(", "),
    primary_assignee: primaryAssigneeId && namePerson(primaryAssigneeId),
    start_date: startDate && formatCalendarDate(startDate),
    due_date: dueDate && formatCalendarDate(dueDate),
    labels: labelIds?.map(nameChoice).join(", "),
    review_link: reviewLink,
  };
  const lines = Object.entries(texts).map(([key, text]) => describe(nameField(key) ?? key, text));
  const customLines = enteredCustomFields.value.map(({ field, value }) =>
    describe(field.name, describeCustomValue(field, value)),
  );
  return [...lines, ...customLines].filter((line) => line !== undefined).join("\n");
});

/** The user can also have emptied a field that starts with a value. */
function describe(name: string, text: string | undefined): string | undefined {
  return text === undefined ? undefined : `${name}: ${text || itemTexts.value.none}`;
}

function describeCustomValue(field: CustomField, value: CustomFieldValue): string {
  if (field.type === "work_items") return listValueIds(value).map(nameReference).join(", ");
  return describeFieldValue(field, value) ?? "";
}

function nameStatus(statusId: string): string {
  const statuses = effective.value?.workflow?.statuses ?? [];
  return statuses.find(({ id }) => id === statusId)?.name ?? itemTexts.value.unnamed;
}

function namePerson(userId: string): string {
  const member = members.value?.find(({ user }) => user.id === userId);
  return member?.user.name ?? itemTexts.value.unnamed;
}
</script>

<template>
  <LostInput
    :detail="messages.create.permissionLost"
    :input="input"
    :discard-label="messages.discardInput"
    @discard="emit('discard')"
  />
</template>
