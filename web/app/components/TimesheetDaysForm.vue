<script setup lang="ts">
import { timesheetMessages } from "~/messages/timesheets";
import type { DaySpan } from "~/utils/civilDays";

/** The first and the last day of a free period. It starts with `span`, which can be incomplete. */
const props = defineProps<{ span: DaySpan }>();
const emit = defineEmits<{ submit: [span: DaySpan] }>();

const messages = useMessages(timesheetMessages);
const form = useTemplateRef("form");
const problemId = useId();

const first = ref(props.span.first);
const last = ref(props.span.last);
const entered = computed(() => ({ first: first.value, last: last.value }));
const isRefused = ref(!isReportable(props.span));

watch(
  () => props.span,
  (span, previous) => {
    if (span.first === previous.first && span.last === previous.last) return;
    first.value = span.first;
    last.value = span.last;
    isRefused.value = !isReportable(span);
  },
);

async function handleSubmit(): Promise<void> {
  isRefused.value = !isReportable(entered.value);
  if (!isRefused.value) return emit("submit", entered.value);
  await nextTick();
  if (form.value) focusFirstInvalidField(form.value);
}
</script>

<template>
  <form ref="form" class="space-y-2" novalidate @submit.prevent="handleSubmit">
    <div class="flex flex-wrap items-end gap-4">
      <TextField
        v-model="first"
        type="date"
        name="from"
        :label="messages.period.from"
        :problem-id="isRefused ? problemId : undefined"
      />
      <TextField
        v-model="last"
        type="date"
        name="to"
        :label="messages.period.to"
        :problem-id="isRefused ? problemId : undefined"
      />
      <Button type="submit" variant="outline" class="touch-target">
        {{ messages.period.show }}
      </Button>
    </div>
    <p v-if="isRefused" :id="problemId" class="text-sm text-destructive">
      {{ messages.period.invalid(MOST_TIMESHEET_DAYS) }}
    </p>
  </form>
</template>
