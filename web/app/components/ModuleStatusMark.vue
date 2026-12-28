<script setup lang="ts">
import {
  CircleCheck,
  CircleDashed,
  CircleDotDashed,
  CirclePause,
  CirclePlay,
  CircleX,
} from "@lucide/vue";
import type { Component } from "vue";

import { moduleMessages } from "~/messages/modules";

/** Says which status people gave a module, with an icon beside the word. */
defineProps<{ status: ModuleStatus }>();

const ICONS: Record<ModuleStatus, Component> = {
  BACKLOG: CircleDotDashed,
  PLANNED: CircleDashed,
  IN_PROGRESS: CirclePlay,
  PAUSED: CirclePause,
  COMPLETED: CircleCheck,
  CANCELLED: CircleX,
};

const messages = useMessages(moduleMessages);
</script>

<template>
  <span
    class="inline-flex min-h-5 shrink-0 items-center gap-1 rounded-sm py-0.5 pr-[6px] pl-1 text-xs font-medium"
    :class="
      status === 'IN_PROGRESS' ? 'bg-theme-subtle text-theme-text' : 'bg-secondary text-foreground'
    "
  >
    <component :is="ICONS[status]" aria-hidden="true" class="size-4 shrink-0" />
    {{ messages.statuses[status] }}
  </span>
</template>
