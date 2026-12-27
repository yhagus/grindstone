<script setup lang="ts">
import { workItemMessages } from "~/messages/workItems";

/** Chooses labels of the project for a work item. */
const props = defineProps<{ labels: readonly ProjectLabel[]; error?: string }>();
const model = defineModel<readonly string[]>({ required: true });

const messages = useMessages(workItemMessages);
const options = computed<Record<string, string>>(() =>
  Object.fromEntries(props.labels.map(({ id, name }) => [id, name])),
);

function findColor(labelId: string): string {
  return props.labels.find(({ id }) => id === labelId)?.color ?? FIRST_COLOR;
}
</script>

<template>
  <CheckboxGroup
    v-if="labels.length > 0"
    v-slot="{ value }"
    v-model="model"
    :name="messages.fields.labelIds"
    :options="options"
    :error="error"
  >
    <ColorMark :color="findColor(value)" class="mr-2" />
  </CheckboxGroup>
  <div v-else class="space-y-2 text-sm">
    <p class="font-medium">{{ messages.fields.labelIds }}</p>
    <p class="text-muted-foreground">{{ messages.noLabels }}</p>
  </div>
</template>
