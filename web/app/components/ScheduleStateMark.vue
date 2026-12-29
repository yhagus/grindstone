<script setup lang="ts">
import { CalendarX2, CirclePause, CirclePlay } from "@lucide/vue";

import { recurringWorkItemMessages } from "~/messages/recurringWorkItems";

/** Says whether a schedule still creates work items, with an icon beside the word. */
const props = defineProps<{ schedule: RecurringWorkItem }>();

const ICONS = { active: CirclePlay, paused: CirclePause, over: CalendarX2 };

const messages = useMessages(recurringWorkItemMessages);
const state = computed(() => {
  if (props.schedule.isPaused) return "paused";
  return props.schedule.next ? "active" : "over";
});
</script>

<template>
  <span
    class="inline-flex min-h-5 shrink-0 items-center gap-1 rounded-sm py-0.5 pr-[6px] pl-1 text-xs font-medium"
    :class="state === 'active' ? 'bg-theme-subtle text-theme-text' : 'bg-secondary text-foreground'"
  >
    <component :is="ICONS[state]" aria-hidden="true" class="size-4 shrink-0" />
    {{ messages.states[state] }}
  </span>
</template>
