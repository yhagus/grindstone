<script setup lang="ts">
import { projectMessages } from "~/messages/projects";

/** Chooses a member of the workspace, or nobody. The model is their user ID, and empty for nobody. */
const props = defineProps<{
  name: string;
  members: { user: { id: string; name: string; email: string } }[];
  hint?: string;
  error?: string;
}>();
const model = defineModel<string>({ required: true });

const messages = useMessages(projectMessages);

const options = computed<Record<string, string>>(() => {
  const people = Object.fromEntries(
    props.members.map(({ user }) => [user.id, `${user.name} (${user.email})`]),
  );
  // Somebody who joined after the list was loaded can hold the place already.
  const unknown = model.value ? { [model.value]: messages.value.unknownPerson } : {};
  return { "": messages.value.nobody, ...unknown, ...people };
});
</script>

<template>
  <SelectField v-model="model" :name="name" :options="options" :hint="hint" :error="error" />
</template>
