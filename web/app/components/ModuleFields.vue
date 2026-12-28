<script setup lang="ts">
import { moduleMessages } from "~/messages/modules";

/** The fields of a module, in the form for a new one and for a change. */
const props = defineProps<{
  workspaceId: string;
  content: ModuleContent;
  members: readonly WorkspaceMember[];
  /** Names the members of the module who left the workspace since. */
  known?: Module["members"];
  errors: ModuleFieldErrors;
  /** Why the API refused the content last. */
  refusal: unknown;
  /** What is saved now in the edited fields that somebody else changed too. */
  stored?: Partial<ModuleContent>;
}>();
const emit = defineEmits<{ change: [edits: Partial<ModuleContent>] }>();

const messages = useMessages(moduleMessages);
const { formatCalendarDate } = useDates();
const { nameOptions } = useAssignablePeople(props.workspaceId, () => undefined);

const memberOptions = computed(() => nameOptions(props.content.memberIds, props.known));

function findName(userId: string): string | undefined {
  const person = props.members.find(({ user }) => user.id === userId)?.user;
  return (person ?? props.known?.find(({ id }) => id === userId))?.name;
}

function describeStored(field: keyof ModuleContent, stored: Partial<ModuleContent>): string {
  const { nobody, nothing, statuses } = messages.value;
  switch (field) {
    case "status":
      return stored.status ? statuses[stored.status] : nothing;
    case "leadId":
      return findName(stored.leadId ?? "") ?? nobody;
    case "memberIds":
      return (stored.memberIds ?? []).flatMap((id) => findName(id) ?? []).join(", ") || nobody;
    case "links":
      return (stored.links ?? []).map(({ title }) => title).join(", ") || nothing;
    case "startDate":
    case "dueDate": {
      const date = stored[field];
      return date ? formatCalendarDate(date) : nothing;
    }
    default:
      return stored[field] || nothing;
  }
}

/** Names what is saved, beside each field in which it differs from the edit. */
const hints = computed(() => {
  const { stored = {} } = props;
  const named: Partial<Record<keyof ModuleContent, string>> = {};
  for (const field of listFields(stored)) {
    named[field] = messages.value.storedNow(describeStored(field, stored));
  }
  return named;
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
  <SelectField
    :model-value="content.status"
    :name="messages.fields.status"
    :options="messages.statuses"
    :hint="hints.status"
    :error="errors.status"
    @update:model-value="emit('change', { status: $event })"
  />
  <ProjectPersonField
    :model-value="content.leadId"
    :name="messages.fields.lead"
    :members="members"
    :hint="hints.leadId"
    :error="errors.leadId"
    @update:model-value="emit('change', { leadId: $event })"
  />
  <CheckboxGroup
    :model-value="content.memberIds"
    :name="messages.fields.members"
    :options="memberOptions"
    :hint="hints.memberIds"
    :error="errors.memberIds"
    @update:model-value="emit('change', { memberIds: $event.toSorted() })"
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
      :model-value="content.dueDate"
      type="date"
      name="dueDate"
      :label="messages.fields.dueDate"
      :hint="hints.dueDate"
      :error="errors.dueDate"
      @update:model-value="emit('change', { dueDate: $event })"
    />
  </div>
  <ModuleLinks
    :model-value="content.links"
    :refusal="refusal"
    :hint="hints.links"
    :error="errors.links"
    @update:model-value="emit('change', { links: $event })"
  />
</template>
