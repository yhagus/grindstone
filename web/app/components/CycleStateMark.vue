<script setup lang="ts">
import { CircleCheck, CircleDashed, CirclePlay } from "@lucide/vue";

import { cycleMessages } from "~/messages/cycles";

/** Says how far a cycle is, with an icon beside the word. */
defineProps<{ state: CycleState }>();

const ICONS = { PLANNED: CircleDashed, ACTIVE: CirclePlay, CLOSED: CircleCheck };

const messages = useMessages(cycleMessages);
</script>

<template>
  <span
    class="inline-flex min-h-5 shrink-0 items-center gap-1 rounded-sm py-0.5 pr-[6px] pl-1 text-xs font-medium"
    :class="state === 'ACTIVE' ? 'bg-theme-subtle text-theme-text' : 'bg-secondary text-foreground'"
  >
    <component :is="ICONS[state]" aria-hidden="true" class="size-4 shrink-0" />
    {{ messages.states[state] }}
  </span>
</template>
