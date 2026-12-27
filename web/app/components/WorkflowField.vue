<script setup lang="ts">
import { workflowMessages } from "~/messages/workflows";

/**
 * Chooses one of `workflows`, or none, whose text is `none`. The model is the ID of the workflow, and
 * empty for none.
 */
const props = defineProps<{
  name: string;
  none: string;
  workflows: readonly Workflow[];
  hint?: string;
  error?: string;
}>();
const model = defineModel<string>({ required: true });

const messages = useMessages(workflowMessages);

const options = computed<Record<string, string>>(() => {
  const known = Object.fromEntries(props.workflows.map(({ id, name }) => [id, name]));
  // One that somebody created after the list was loaded can be chosen already.
  const unknown = model.value ? { [model.value]: messages.value.ofList.title } : {};
  return { "": props.none, ...unknown, ...known };
});
</script>

<template>
  <SelectField v-model="model" :name="name" :options="options" :hint="hint" :error="error" />
</template>
