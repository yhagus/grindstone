<script setup lang="ts">
import { cycleMessages } from "~/messages/cycles";

/** The fields of a cycle, in the form for a new one and for a change. */
const props = defineProps<{
  content: CycleContent;
  members: readonly WorkspaceMember[];
  errors: CycleFieldErrors;
  /** What is saved now in the edited fields that somebody else changed too. */
  stored?: Partial<CycleContent>;
}>();
const emit = defineEmits<{ change: [edits: Partial<CycleContent>] }>();

const messages = useMessages(cycleMessages);
const { formatCalendarDate } = useDates();

/** Names what is saved, beside each field in which it differs from the edit. */
const hints = computed<Partial<CycleContent>>(() => {
  const { name, description, ownerId, startDate, endDate } = props.stored ?? {};
  const { storedNow, nobody, nothing } = messages.value;
  const owner = props.members.find(({ user }) => user.id === ownerId)?.user.name;
  return {
    name: name && storedNow(name),
    description: description === undefined ? undefined : storedNow(description || nothing),
    ownerId: ownerId === undefined ? undefined : storedNow(owner ?? nobody),
    startDate: startDate && storedNow(formatCalendarDate(startDate)),
    endDate: endDate && storedNow(formatCalendarDate(endDate)),
  };
});
</script>

<template>
  <TextField
    :model-value="content.name"
    name="name"
    autocomplete="off"
    :label="messages.fields.name"
    :hint="hints.name"
    :error="errors.name"
    @update:model-value="emit('change', { name: $event })"
  />
  <TextAreaField
    :model-value="content.description"
    name="description"
    :label="messages.fields.description"
    :hint="hints.description"
    :error="errors.description"
    @update:model-value="emit('change', { description: $event })"
  />
  <ProjectPersonField
    :model-value="content.ownerId"
    :name="messages.fields.owner"
    :members="members"
    :hint="hints.ownerId"
    :error="errors.ownerId"
    @update:model-value="emit('change', { ownerId: $event })"
  />
  <div class="grid gap-5 sm:grid-cols-2">
    <TextField
      :model-value="content.startDate"
      type="date"
      name="startDate"
      :label="messages.fields.startDate"
      :hint="hints.startDate"
      :error="errors.startDate"
      @update:model-value="emit('change', { startDate: $event })"
    />
    <TextField
      :model-value="content.endDate"
      type="date"
      name="endDate"
      :label="messages.fields.endDate"
      :hint="hints.endDate"
      :error="errors.endDate"
      @update:model-value="emit('change', { endDate: $event })"
    />
  </div>
</template>
