<script setup lang="ts">
import { automationRunMessages } from "~/messages/automationRuns";

/** Every attempt of a run, also those that an error or the end of the server cut short. */
const props = defineProps<{ details: AutomationRunDetails }>();

const messages = useMessages(automationRunMessages);
const { describeAttempt } = useAutomationRunTexts();
const { formatDateTime } = useDates();
const titleId = useId();

const emptyText = computed(() => {
  const { noneYet, none, hidden } = messages.value.attempts;
  switch (props.details.run.state) {
    case "withheld":
      return hidden;
    case "pending":
      return noneYet;
    default:
      return none;
  }
});

function describeTimes({ startedAt, finishedAt }: AutomationRunAttempt): string {
  const { started, lasted } = messages.value.attempts;
  const start = formatDateTime(startedAt);
  return finishedAt ? lasted(start, formatDateTime(finishedAt)) : started(start);
}
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4">
    <h2 :id="titleId" class="text-xl font-semibold">{{ messages.attempts.title }}</h2>
    <p v-if="details.attempts.length === 0" class="text-sm">{{ emptyText }}</p>
    <template v-else>
      <p class="text-sm text-muted-foreground">{{ messages.attempts.detail }}</p>
      <ol class="divide-y border-y text-sm">
        <li v-for="attempt in details.attempts" :key="attempt.number" class="space-y-1 py-3">
          <p class="font-medium">
            {{ messages.attempts.numbered(attempt.number) }}: {{ describeAttempt(attempt).label }}
          </p>
          <p>
            {{ describeAttempt(attempt).detail }}
            <template v-if="attempt.stoppedAtAction !== undefined">
              {{ messages.attempts.stoppedAt(attempt.stoppedAtAction + 1) }}
            </template>
          </p>
          <p class="text-muted-foreground">{{ describeTimes(attempt) }}</p>
        </li>
      </ol>
    </template>
  </section>
</template>
