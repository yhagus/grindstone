<script setup lang="ts">
import { customFieldMessages } from "~/messages/customFields";

/** Chooses one member of the workspace, or several with `hasSeveral`, as the value of a custom field. */
const props = defineProps<{
  workspaceId: string;
  hasSeveral: boolean;
  label: string;
  error?: string;
}>();
const model = defineModel<CustomFieldValue>({ required: true });

const messages = useMessages(customFieldMessages);
const { data: members, error: loadError, refresh } = useWorkspaceMembers(props.workspaceId);

const person = computed({
  get: () => (typeof model.value === "string" ? model.value : ""),
  set: (userId) => {
    model.value = userId || null;
  },
});
const people = computed({
  get: () => listValueIds(model.value),
  set: (userIds) => {
    model.value = userIds.length > 0 ? [...userIds] : null;
  },
});

const names = computed<Record<string, string>>(() => {
  const known = (members.value ?? []).map(({ user }) => [user.id, `${user.name} (${user.email})`]);
  const chosen = [person.value, ...people.value].filter(Boolean);
  // Somebody can have left the workspace since, and whoever sees that can take them out.
  const unknown = chosen.map((userId) => [userId, messages.value.value.unknownPerson]);
  return { ...Object.fromEntries(unknown), ...Object.fromEntries(known) };
});
</script>

<template>
  <LoadFailure v-if="loadError" :error="loadError.cause" @retry="refresh()" />
  <p v-else-if="!members" role="status" class="text-sm text-muted-foreground">
    {{ messages.value.loadingPeople }}
  </p>
  <CheckboxGroup
    v-else-if="hasSeveral"
    v-model="people"
    :name="label"
    :options="names"
    :error="error"
  />
  <SelectField
    v-else
    v-model="person"
    :name="label"
    :options="{ '': messages.value.none, ...names }"
    :error="error"
  />
</template>
