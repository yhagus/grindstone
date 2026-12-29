<script setup lang="ts">
import { automationMessages } from "~/messages/automations";

/** Chooses members of the workspace for an action of a rule. */
const props = defineProps<{ workspaceId: string; label: string; error?: string }>();
const userIds = defineModel<readonly string[]>({ required: true });

const messages = useMessages(automationMessages);
const { people, failure, reload, nameOptions } = useAssignablePeople(
  props.workspaceId,
  () => undefined,
);
</script>

<template>
  <LoadFailure v-if="failure" :error="failure" @retry="reload" />
  <p v-else-if="!people" role="status" class="text-sm text-muted-foreground">
    {{ messages.fields.actions.loadingPeople }}
  </p>
  <CheckboxGroup
    v-else
    v-model="userIds"
    :name="label"
    :options="nameOptions(userIds)"
    :error="error"
  />
</template>
