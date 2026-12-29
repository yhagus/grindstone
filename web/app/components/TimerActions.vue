<script setup lang="ts">
import { timeTrackingMessages } from "~/messages/timeTracking";

/** Pauses, resumes and stops an open timer of the user. `stop` can do more than that, such as save a text. */
const props = defineProps<{
  workspaceId: string;
  timer: OpenTimer;
  outcome: TimeOutcomeControl;
  stop?: (timer: OpenTimer) => Promise<TimeEntry>;
}>();

defineSlots<{ default?(): unknown }>();

const messages = useMessages(timeTrackingMessages);
const { explainTimeRefusal } = useTimeEntryRefusals();
const openTimers = useOpenTimers(props.workspaceId);

/** Whether the timer is still there after a refusal, in a state that `isAllowed` accepts. */
function isStill(entryId: string, isAllowed: (entry: TimeEntry) => boolean): boolean {
  const timers = openTimers.timers.value ?? [];
  return timers.some(({ entry }) => entry.id === entryId && isAllowed(entry));
}

function handleStep(): Promise<void> {
  const { timer, outcome } = props;
  const isPausing = timer.entry.canPause;
  return outcome.runForButton(
    async () => {
      await openTimers.step(timer, isPausing ? "pause" : "resume");
      return { kind: isPausing ? "paused" : "resumed" };
    },
    () => isStill(timer.entry.id, ({ canPause, canResume }) => canPause || canResume),
  );
}

function handleStop(): Promise<void> {
  const { timer, outcome, stop } = props;
  return outcome.runForButton(
    async () => {
      const { elapsedSeconds } = await (stop ?? openTimers.stop)(timer);
      return { kind: "stopped", seconds: elapsedSeconds };
    },
    () => isStill(timer.entry.id, ({ canStop }) => canStop),
  );
}
</script>

<template>
  <div class="flex flex-wrap items-start gap-2">
    <RowAction
      v-if="timer.entry.canPause || timer.entry.canResume"
      :label="timer.entry.canPause ? messages.timer.pause : messages.timer.resume"
      :subject="timer.item.key"
      :run="handleStep"
      :explain="explainTimeRefusal"
    />
    <RowAction
      v-if="timer.entry.canStop"
      :label="messages.timer.stop"
      :subject="timer.item.key"
      :run="handleStop"
      :explain="explainTimeRefusal"
    />
    <slot />
  </div>
</template>
