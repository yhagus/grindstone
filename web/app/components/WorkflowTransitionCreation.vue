<script setup lang="ts">
import { transitionMessages } from "~/messages/transitions";

/** Adds a transition by choosing its two statuses, which does the same as drawing it. */
const props = defineProps<{ statuses: readonly WorkflowStatus[]; isSubmitting: boolean }>();
const emit = defineEmits<{ submit: [] }>();
/** What the user chose, also by drawing when that could not be saved. */
const ends = defineModel<TransitionEnds>({ required: true });

const messages = useMessages(transitionMessages);
const isIncomplete = ref(false);
const hasBothEnds = computed(() => Boolean(ends.value.fromStatusId && ends.value.toStatusId));

function handleSubmit(): void {
  isIncomplete.value = !hasBothEnds.value;
  if (hasBothEnds.value && !props.isSubmitting) emit("submit");
}
</script>

<template>
  <p v-if="statuses.length < 2" class="text-sm">{{ messages.create.tooFewStatuses }}</p>
  <form v-else class="max-w-3xl space-y-4" novalidate @submit.prevent="handleSubmit">
    <TransitionEndFields
      v-model="ends"
      :statuses="statuses"
      :shows-missing="isIncomplete && !hasBothEnds"
    />
    <Button
      type="submit"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isSubmitting"
    >
      {{ isSubmitting ? messages.create.submitting : messages.create.submit }}
    </Button>
  </form>
</template>
