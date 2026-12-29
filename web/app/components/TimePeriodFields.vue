<script setup lang="ts">
import { X } from "@lucide/vue";

import { timeTrackingMessages } from "~/messages/timeTracking";

/** One time of work in a form. The end and the duration follow each other. */
const props = defineProps<{
  period: WorkPeriod;
  number: number;
  timeZone: string;
  /** Says that something is missing. */
  error?: string;
  isRemovable: boolean;
}>();
const emit = defineEmits<{ change: [period: WorkPeriod]; remove: [] }>();

const messages = useMessages(timeTrackingMessages);
const { formatCalendarDate } = useDates();
const errorId = useId();
const problemId = computed(() => (props.error ? errorId : undefined));
const otherEndDay = computed(() => findOtherEndDay(props.period, props.timeZone));

const SECONDS_STEP = "1";
/** A timer measures seconds, which the browser would refuse in a field for minutes. */
const step = [props.period.start, props.period.end].some((time) => time.split(":").length > 2)
  ? SECONDS_STEP
  : undefined;

function change(field: "day" | "start" | "end" | "duration", text: string): void {
  emit("change", changeWorkPeriod(props.period, field, text, props.timeZone));
}
</script>

<template>
  <fieldset class="space-y-3 rounded-md border p-3">
    <legend class="px-1 text-xs font-medium">{{ messages.form.period(number) }}</legend>
    <div class="grid grid-cols-2 gap-3 @2xl:grid-cols-4">
      <TextField
        :model-value="period.day"
        type="date"
        name="day"
        :label="messages.form.day"
        :problem-id="problemId"
        @update:model-value="change('day', $event)"
      />
      <TextField
        :model-value="period.start"
        type="time"
        name="start"
        :step="step"
        :label="messages.form.start"
        :problem-id="problemId"
        @update:model-value="change('start', $event)"
      />
      <TextField
        :model-value="period.end"
        type="time"
        name="end"
        :step="step"
        :label="messages.form.end"
        :problem-id="problemId"
        @update:model-value="change('end', $event)"
      />
      <TextField
        :model-value="period.duration"
        name="duration"
        autocomplete="off"
        :label="messages.form.duration"
        :problem-id="problemId"
        @update:model-value="change('duration', $event)"
      />
    </div>
    <p v-if="otherEndDay">{{ messages.form.endsOn(formatCalendarDate(otherEndDay)) }}</p>
    <p v-if="error" :id="errorId" class="text-destructive">{{ error }}</p>
    <Button
      v-if="isRemovable"
      type="button"
      variant="ghost"
      size="sm"
      class="touch-target"
      :aria-label="`${messages.form.removePeriod}: ${number}`"
      @click="emit('remove')"
    >
      <X aria-hidden="true" />
      {{ messages.form.removePeriod }}
    </Button>
  </fieldset>
</template>
