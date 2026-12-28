<script setup lang="ts">
import { workItemMessages } from "~/messages/workItems";

/** Edits the start and the due date of the open work item together, because one limits the other. */
const props = defineProps<{ openItem: OpenWorkItem }>();

const FIELDS = ["startDate", "dueDate"] as const;
type DateField = (typeof FIELDS)[number];

const messages = useMessages(workItemMessages);
const { formatCalendarDate } = useDates();
const edit = useWorkItemEdit(props.openItem, FIELDS);
const { content, stored, error } = edit;
const { fields: errors, isExplained } = useWorkItemFieldErrors(error);

const visibleFields = computed(() => FIELDS.filter((field) => field in stored.value));
const name = computed(() =>
  visibleFields.value.map((field) => messages.value.fields[field]).join(", "),
);

function describeDay(day: string | undefined): string {
  return day ? formatCalendarDate(day) : messages.value.none;
}

/** What is wrong with the date. When it does not fit one that the user cannot edit, that is said here too. */
function explain(field: DateField): string | undefined {
  const other = field === "startDate" ? "dueDate" : "startDate";
  const isOtherRefused = errors.value[other] !== undefined && !props.openItem.canEdit(other);
  return errors.value[field] ?? (isOtherRefused ? messages.value.dateOrder : undefined);
}

function describe(values: WorkItemEdits): string {
  return FIELDS.filter((field) => field in values)
    .map((field) => `${messages.value.fields[field]}: ${describeDay(values[field])}`)
    .join("\n");
}
</script>

<template>
  <WorkItemProperty
    :edit="edit"
    :name="name"
    :can-edit="visibleFields.some((field) => openItem.canEdit(field))"
    :describe="describe"
    :is-explained="isExplained"
  >
    <template v-for="field in visibleFields" :key="field">
      <TextField
        v-if="openItem.canEdit(field)"
        :model-value="content[field] ?? ''"
        :label="messages.fields[field]"
        :name="field"
        type="date"
        :error="explain(field)"
        @update:model-value="edit.change({ [field]: $event })"
      />
      <div v-else class="space-y-1 text-sm">
        <p class="font-medium">{{ messages.fields[field] }}</p>
        <p>{{ describeDay(stored[field]) }}</p>
      </div>
    </template>
  </WorkItemProperty>
</template>
