<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import type { components } from "~/generated/api";
import { trashMessages } from "~/messages/trash";

/** Changes how many days the workspace keeps what was deleted, also what is in the Trash already. */
const props = defineProps<{ workspaceId: string; retentionDays: number }>();
const emit = defineEmits<{ saved: [settings: components["schemas"]["v1TrashSettings"]] }>();

const messages = useMessages(trashMessages);
const { describeApiError } = useApiErrorMessages();
const { changeRetention } = useTrashRequests(props.workspaceId);

/** What the user typed. Until then, the field shows the saved period. */
const typed = ref<string>();
const isSaved = ref(false);
const days = computed({
  get: () => typed.value ?? String(props.retentionDays),
  set: (text) => {
    typed.value = text;
    isSaved.value = false;
    error.value = undefined;
  },
});

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  isSaved.value = false;
  const sent = days.value;
  if (!isPossiblePeriod(sent)) throw new RangeError("Not a possible period");
  const saved = await changeRetention(Number(sent));
  // The user may have typed on while the request was on its way.
  if (days.value === sent) {
    typed.value = undefined;
    isSaved.value = true;
  }
  emit("saved", saved);
});

function isPossiblePeriod(text: string): boolean {
  const { least, most } = TRASH_RETENTION;
  return /^\d+$/.test(text) && Number(text) >= least && Number(text) <= most;
}

const daysError = computed(() => {
  const isInvalid =
    error.value instanceof RangeError || rejectedFields(error.value).includes("retentionDays");
  const { least, most } = TRASH_RETENTION;
  return isInvalid ? messages.value.retention.invalid(least, most) : undefined;
});
const problem = computed(() =>
  error.value && !daysError.value ? describeApiError(error.value) : undefined,
);
</script>

<template>
  <!-- The form validates the field, so the browser's own messages are turned off. -->
  <form class="space-y-4" novalidate @submit.prevent="submit">
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <TextField
      v-model="days"
      :label="messages.retention.days"
      name="retention-days"
      inputmode="numeric"
      autocomplete="off"
      class="max-w-32"
      :error="daysError"
    />
    <p class="text-sm">{{ messages.retention.warning }}</p>
    <div class="flex flex-wrap items-center gap-3">
      <Button
        type="submit"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting"
      >
        {{ isSubmitting ? messages.retention.submitting : messages.retention.submit }}
      </Button>
      <p v-if="isSaved" role="status" class="text-sm text-success">
        {{ messages.retention.saved }}
      </p>
    </div>
  </form>
</template>
