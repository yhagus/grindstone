<script setup lang="ts">
import type { components } from "~/generated/api";
import { recurringWorkItemMessages } from "~/messages/recurringWorkItems";

/**
 * The fields of a schedule, in the form for a new one and for a change. `error` is why the API refused the
 * form last. `schedule` is the one to change, and `stored` holds what is saved now in the edited fields that
 * somebody else changed too.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  tree: WorkspaceTree;
  content: RecurringWorkItemContent;
  error: unknown;
  schedule?: RecurringWorkItem;
  stored?: Partial<RecurringWorkItemContent>;
}>();
const emit = defineEmits<{ change: [edits: Partial<RecurringWorkItemContent>] }>();

const messages = useMessages(recurringWorkItemMessages);
const { namePlace } = useTreeNames();
const { nameList } = useRecurringWorkItemTexts();
const { formatCalendarDate, formatTimeOfDay } = useDates();
const { fields: errors } = useRecurringWorkItemErrors(computed(() => props.error));

const lists = computed(() => listSchedulableLists(props.tree));
const isListPossible = computed(() => lists.value.some(({ id }) => id === props.content.listId));
/** The values that the user may not view could become visible in another list, so the API refuses that. */
const isListLocked = computed(() => props.schedule?.hasHiddenValues ?? false);

function nameChosenList(listId: string): string {
  const { schedule, tree } = props;
  if (schedule?.list.id === listId) return nameList(tree, schedule.list);
  const entry = tree.find(listId);
  return entry ? namePlace(tree, entry) : messages.value.nameUnavailable;
}

const listNames = computed<Record<string, string>>(() => {
  const { listId } = props.content;
  if (isListLocked.value) return { [listId]: nameChosenList(listId) };
  const names = lists.value.map(({ id }) => [id, nameChosenList(id)]);
  const chosen = isListPossible.value
    ? {}
    : { [listId]: listId ? nameChosenList(listId) : messages.value.hints.chooseList };
  return { ...chosen, ...Object.fromEntries(names) };
});
const listError = computed(() => {
  if (errors.value.listId) return errors.value.listId;
  if (!props.content.listId || isListPossible.value) return undefined;
  const obstacle =
    props.schedule?.list.id === props.content.listId
      ? findScheduleObstacle(props.tree, props.schedule)
      : undefined;
  return obstacle ? messages.value.obstacles[obstacle] : messages.value.hints.lostList;
});

/** Names what is saved, beside each field in which it differs from the edit. */
const storedHints = computed(() => {
  const { listId, name, timeZone, startDate, endDate, timeOfDay } = props.stored ?? {};
  const { storedNow } = messages.value.hints;
  const { noEnd } = messages.value.fields;
  return {
    list: listId && storedNow(nameChosenList(listId)),
    name: name && storedNow(name),
    timeZone: timeZone && storedNow(nameTimeZone(timeZone)),
    startDate: startDate && storedNow(formatCalendarDate(startDate)),
    endDate:
      endDate === undefined ? undefined : storedNow(endDate ? formatCalendarDate(endDate) : noEnd),
    timeOfDay: timeOfDay && storedNow(formatTimeOfDay(timeOfDay)),
  };
});
const listHint = computed(
  () => storedHints.value.list ?? messages.value.hints[isListLocked.value ? "lockedList" : "list"],
);
</script>

<template>
  <div class="space-y-5">
    <SelectField
      :model-value="content.listId"
      :name="messages.fields.list"
      :options="listNames"
      :hint="listHint"
      :error="listError"
      @update:model-value="emit('change', { listId: $event })"
    />
    <TextField
      :model-value="content.name"
      name="name"
      autocomplete="off"
      :label="messages.fields.name"
      :hint="storedHints.name"
      :error="errors.name"
      @update:model-value="emit('change', { name: $event })"
    />
    <RecurrenceFields
      :model-value="content.recurrence"
      :errors="errors"
      :stored="stored?.recurrence"
      @update:model-value="emit('change', { recurrence: $event })"
    />
    <div class="grid items-start gap-5 sm:grid-cols-2">
      <TextField
        :model-value="content.startDate"
        type="date"
        name="firstDay"
        :label="messages.fields.startDate"
        :hint="storedHints.startDate"
        :error="errors.startDate"
        @update:model-value="emit('change', { startDate: $event })"
      />
      <TextField
        :model-value="content.endDate"
        type="date"
        name="lastDay"
        :label="messages.fields.endDate"
        :hint="storedHints.endDate"
        :error="errors.endDate"
        @update:model-value="emit('change', { endDate: $event })"
      />
      <TextField
        :model-value="content.timeOfDay"
        type="time"
        name="timeOfDay"
        :label="messages.fields.timeOfDay"
        :hint="storedHints.timeOfDay"
        :error="errors.timeOfDay"
        @update:model-value="emit('change', { timeOfDay: $event })"
      />
      <SelectField
        :model-value="content.timeZone"
        :name="messages.fields.timeZone"
        :options="nameTimeZones(content.timeZone)"
        :hint="storedHints.timeZone ?? messages.hints.timeZone"
        :error="errors.timeZone"
        @update:model-value="emit('change', { timeZone: $event })"
      />
    </div>
    <RecurrencePreview :workspace-id="workspace.id" :content="content" />

    <p v-if="schedule?.hasHiddenValues" class="text-sm">{{ messages.values.hidden }}</p>
    <p v-if="stored?.values" role="status" class="text-sm">{{ messages.values.contested }}</p>
    <RecurringWorkItemValues
      v-if="isListPossible"
      :key="content.listId"
      :workspace="workspace"
      :list-id="content.listId"
      :values="content.values"
      :refusal="error"
      @change="emit('change', { values: $event })"
    />
    <p v-else-if="!isListLocked" class="text-sm text-muted-foreground">
      {{ messages.values.withoutList }}
    </p>
    <p class="text-sm">{{ messages.access }}</p>
  </div>
</template>
