<script setup lang="ts">
import { timeTrackingMessages } from "~/messages/timeTracking";
import { workItemMessages } from "~/messages/workItems";

/**
 * Recorded time in the section of a work item, or the open timer of somebody else. Its form takes the place of
 * the buttons, and stays with its input when the entry is gone.
 */
const props = defineProps<{
  entry: TimeEntry;
  /** Whether nobody can find the entry any more. */
  isGone: boolean;
  isReadOnly: boolean;
  isCorrecting: boolean;
  correct: (correction: TimeEntryCorrection) => Promise<void>;
  stop: () => Promise<void>;
  remove: () => Promise<void>;
}>();
const emit = defineEmits<{
  open: [];
  close: [];
}>();

const messages = useMessages(timeTrackingMessages);
const itemTexts = useMessages(workItemMessages);
const { explainTimeRefusal } = useTimeEntryRefusals();
const { formatDuration } = useDurations();
const { formatDateTime, formatDateTimeRange } = useDates();
const row = useTemplateRef("row");

const canEdit = computed(() => props.entry.canEdit && !props.isReadOnly && !props.isGone);
const blocked = computed(() => {
  if (props.isGone) return messages.value.form.gone;
  return canEdit.value ? undefined : messages.value.form.blocked;
});
const spans = computed(() => listWorkedSpans(props.entry));
/** From the beginning of the work to its end, however many pauses there were. */
const range = computed(() => {
  const startedAt = props.entry.intervals[0]?.startedAt ?? props.entry.createdAt;
  const endedAt = props.entry.intervals.at(-1)?.endedAt;
  return endedAt
    ? formatDateTimeRange(startedAt, endedAt)
    : messages.value.since(formatDateTime(startedAt));
});
const subject = computed(() => props.entry.description || range.value);

watch(
  () => props.isCorrecting,
  async (isStillCorrecting) => {
    if (isStillCorrecting) return;
    await nextTick();
    if (document.activeElement === document.body) {
      row.value?.querySelector<HTMLElement>("[data-correct]")?.focus();
    }
  },
);
</script>

<template>
  <li ref="row" class="space-y-2 py-3">
    <div class="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
      <p class="min-w-0 flex-1 basis-48 font-medium wrap-anywhere">
        <template v-if="entry.description">{{ entry.description }}</template>
        <span v-else class="font-normal text-muted-foreground">{{ messages.noDescription }}</span>
      </p>
      <p class="font-medium">
        <template v-if="entry.state === 'recorded'">{{
          formatDuration(entry.elapsedSeconds)
        }}</template>
        <template v-else>
          {{ messages.state[entry.state] }}&nbsp;· <TimerClock :entry="entry" />
        </template>
      </p>
    </div>
    <p class="wrap-anywhere text-muted-foreground">
      {{ entry.person?.name ?? itemTexts.details.deletedUser }}&nbsp;·
      {{ messages.source[entry.source] }}
      <template v-if="spans.length <= 1">&nbsp;· {{ range }}</template>
    </p>
    <details v-if="spans.length > 1" class="text-muted-foreground">
      <summary class="touch-target cursor-pointer rounded-sm wrap-anywhere">
        {{ messages.periods(spans.length, range) }}
      </summary>
      <ul class="mt-1 space-y-1 pl-4">
        <li v-for="span in spans" :key="span.startedAt">
          {{ formatDateTimeRange(span.startedAt, span.endedAt) }}
        </li>
      </ul>
    </details>

    <TimeEntryForm
      v-if="isCorrecting"
      :entry="entry"
      :blocked="blocked"
      :send="correct"
      @close="emit('close')"
    />
    <div v-else class="flex flex-wrap items-start gap-2 empty:hidden">
      <RowAction
        v-if="entry.canStop && entry.state !== 'recorded' && !isReadOnly"
        :label="messages.timer.stop"
        :subject="subject"
        :run="stop"
        :explain="explainTimeRefusal"
      />
      <Button
        v-if="canEdit"
        type="button"
        variant="outline"
        size="sm"
        class="touch-target"
        data-correct
        :aria-label="`${messages.form.correct}: ${subject}`"
        @click="emit('open')"
      >
        {{ messages.form.correct }}
      </Button>
      <RowAction
        v-if="canEdit"
        :label="messages.remove.submit"
        :subject="subject"
        :question="messages.remove.question(formatDuration(entry.elapsedSeconds))"
        :run="remove"
        :explain="explainTimeRefusal"
      />
    </div>
  </li>
</template>
