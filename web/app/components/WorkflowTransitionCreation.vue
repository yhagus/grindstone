<script setup lang="ts">
import { transitionMessages } from "~/messages/transitions";

/** Adds a transition by choosing its two statuses, which does the same as drawing it. */
const props = defineProps<{ statuses: readonly WorkflowStatus[]; isSubmitting: boolean }>();
const emit = defineEmits<{ submit: [] }>();
/** What the user chose, also by drawing when that could not be saved. */
const ends = defineModel<TransitionEnds>({ required: true });

const messages = useMessages(transitionMessages);
const isIncomplete = ref(false);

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
const hasBothEnds = computed(() => Boolean(fromStatusId.value && toStatusId.value));
const missing = computed(() =>
  isIncomplete.value && !hasBothEnds.value ? messages.value.create.incomplete : undefined,
);

function toOptions(statuses: readonly WorkflowStatus[]): Record<string, string> {
  const names = Object.fromEntries(statuses.map(({ id, name }) => [id, name]));
  return { "": messages.value.create.choose, ...names };
}

function handleSubmit(): void {
  isIncomplete.value = !hasBothEnds.value;
  if (hasBothEnds.value && !props.isSubmitting) emit("submit");
}
</script>

<template>
  <p v-if="statuses.length < 2" class="text-sm">{{ messages.create.tooFewStatuses }}</p>
  <form
    v-else
    class="grid max-w-3xl items-start gap-4 sm:grid-cols-2"
    novalidate
    @submit.prevent="handleSubmit"
  >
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
    <Button
      type="submit"
      class="touch-target justify-self-start aria-disabled:opacity-50"
      :aria-disabled="isSubmitting"
    >
      {{ isSubmitting ? messages.create.submitting : messages.create.submit }}
    </Button>
  </form>
</template>
