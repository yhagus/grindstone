<script setup lang="ts">
import { workItemScheduleMessages } from "~/messages/workItemSchedule";
import { workItemTimelineMessages } from "~/messages/workItemTimeline";
import type { DaySpan } from "~/utils/civilDays";
import type { Allocation } from "~/utils/workItemTimeline";

/** How many work items a row of a Timeline has on the days of a column. */
const props = defineProps<{
  /** `undefined` while nothing is known about it. */
  allocation: Allocation | undefined;
  span: DaySpan;
}>();

const messages = useMessages(workItemTimelineMessages);
const scheduleTexts = useMessages(workItemScheduleMessages);
const { formatCalendarDate } = useDates();

const count = computed(() => props.allocation?.inParts.get(props.span.first) ?? 0);
const days = computed(() => {
  const { first, last } = props.span;
  const [start, end] = [formatCalendarDate(first), formatCalendarDate(last)];
  return first === last ? start : scheduleTexts.value.span(start, end);
});
const texts = computed(() => {
  const { count: describe, atLeast, unknown } = messages.value;
  if (props.allocation?.isComplete) return { short: `${count.value}`, long: describe(count.value) };
  if (count.value === 0) return { short: "?", long: unknown };
  return { short: `≥ ${count.value}`, long: atLeast(count.value) };
});
</script>

<template>
  <span
    class="flex h-full items-center justify-center text-xs tabular-nums"
    :class="count > 0 ? 'font-semibold text-foreground' : 'text-muted-foreground'"
  >
    <span aria-hidden="true">{{ texts.short }}</span>
    <span class="sr-only">{{ messages.on(days, texts.long) }}</span>
  </span>
</template>
