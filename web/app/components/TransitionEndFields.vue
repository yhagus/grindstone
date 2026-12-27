<script setup lang="ts">
import { transitionMessages } from "~/messages/transitions";

/** Two lists for the statuses of a transition. With `showsMissing`, an empty one says what to do. */
const props = defineProps<{ statuses: readonly WorkflowStatus[]; showsMissing: boolean }>();
const ends = defineModel<TransitionEnds>({ required: true });

const messages = useMessages(transitionMessages);

const fromStatusId = computed({
  get: () => ends.value.fromStatusId,
  set: (chosen) => {
    const { toStatusId } = ends.value;
    // A transition cannot lead back to its own start.
    ends.value = { fromStatusId: chosen, toStatusId: toStatusId === chosen ? "" : toStatusId };
  },
});
const toStatusId = computed({
  get: () => ends.value.toStatusId,
  set: (chosen) => {
    ends.value = { ...ends.value, toStatusId: chosen };
  },
});
const fromOptions = computed(() => toOptions(props.statuses));
const toOptionsLeft = computed(() =>
  toOptions(props.statuses.filter(({ id }) => id !== fromStatusId.value)),
);
const missing = computed(() => (props.showsMissing ? messages.value.create.incomplete : undefined));

function toOptions(statuses: readonly WorkflowStatus[]): Record<string, string> {
  const names = Object.fromEntries(statuses.map(({ id, name }) => [id, name]));
  return { "": messages.value.create.choose, ...names };
}
</script>

<template>
  <div class="grid items-start gap-4 sm:grid-cols-2">
    <SelectField
      v-model="fromStatusId"
      :name="messages.create.from"
      :options="fromOptions"
      :error="fromStatusId ? undefined : missing"
    />
    <SelectField
      v-model="toStatusId"
      :name="messages.create.to"
      :options="toOptionsLeft"
      :error="toStatusId ? undefined : missing"
    />
  </div>
</template>
