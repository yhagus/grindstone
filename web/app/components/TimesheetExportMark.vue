<script setup lang="ts">
import { CircleCheck, CircleX, Clock, History } from "@lucide/vue";

import { timesheetMessages } from "~/messages/timesheets";

/** Says how far a file is, with an icon beside the word. */
defineProps<{ state: TimesheetExport["state"] | "outdated" }>();

const MARKS = {
  pending: { icon: Clock, classes: "bg-secondary text-foreground" },
  ready: { icon: CircleCheck, classes: "bg-success-subtle text-success" },
  failed: { icon: CircleX, classes: "bg-secondary text-destructive" },
  outdated: { icon: History, classes: "bg-warning-subtle text-warning" },
};

const messages = useMessages(timesheetMessages);
</script>

<template>
  <span
    class="inline-flex min-h-5 shrink-0 items-center gap-1 rounded-sm py-0.5 pr-[6px] pl-1 text-xs font-medium"
    :class="MARKS[state].classes"
  >
    <component :is="MARKS[state].icon" aria-hidden="true" class="size-4 shrink-0" />
    {{ messages.exports.states[state] }}
  </span>
</template>
