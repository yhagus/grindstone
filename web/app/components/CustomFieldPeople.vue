<script setup lang="ts">
import { customFieldMessages } from "~/messages/customFields";

/**
 * Chooses one person, or several with `hasSeveral`, as the value of a custom field. With `listId`, these
 * are the people who could be assigned in that list, otherwise every member of the workspace.
 */
const props = defineProps<{
  workspaceId: string;
  listId?: string;
  hasSeveral: boolean;
  label: string;
  error?: string;
}>();
const model = defineModel<CustomFieldValue>({ required: true });

const messages = useMessages(customFieldMessages);
const {
  people: offered,
  failure,
  reload,
  nameOptions,
} = useAssignablePeople(props.workspaceId, () => props.listId);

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

const names = computed(() => nameOptions([person.value, ...people.value].filter(Boolean)));
</script>

<template>
  <LoadFailure v-if="failure" :error="failure" @retry="reload" />
  <p v-else-if="!offered" role="status" class="text-sm text-muted-foreground">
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
