<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

interface RetentionTexts {
  days: string;
  invalid(least: number, most: number): string;
  /** What a change does to everything that is there already. */
  warning: string;
  submit: string;
  submitting: string;
  saved: string;
}

/** Changes for how many days the workspace keeps something. `save` sends it, and `retentionDays` follows. */
const props = defineProps<{
  retentionDays: number;
  texts: RetentionTexts;
  save: (retentionDays: number) => Promise<void>;
}>();

const { describeApiError } = useApiErrorMessages();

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
  await props.save(Number(sent));
  // The user may have typed on while the request was on its way.
  if (days.value === sent) {
    typed.value = undefined;
    isSaved.value = true;
  }
});

function isPossiblePeriod(text: string): boolean {
  const { least, most } = RETENTION_PERIOD;
  return /^\d+$/.test(text) && Number(text) >= least && Number(text) <= most;
}

const daysError = computed(() => {
  const isInvalid =
    error.value instanceof RangeError || rejectedFields(error.value).includes("retentionDays");
  const { least, most } = RETENTION_PERIOD;
  return isInvalid ? props.texts.invalid(least, most) : undefined;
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
      :label="texts.days"
      name="retention-days"
      inputmode="numeric"
      autocomplete="off"
      class="max-w-32"
      :error="daysError"
    />
    <p class="text-sm">{{ texts.warning }}</p>
    <div class="flex flex-wrap items-center gap-3">
      <Button
        type="submit"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting"
      >
        {{ isSubmitting ? texts.submitting : texts.submit }}
      </Button>
      <p v-if="isSaved" role="status" class="text-sm text-success">
        {{ texts.saved }}
      </p>
    </div>
  </form>
</template>
