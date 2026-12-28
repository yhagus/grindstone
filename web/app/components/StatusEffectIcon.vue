<script setup lang="ts">
import { CircleCheck, CircleDashed, CircleDot, CircleX } from "@lucide/vue";

/** The sign for what a status means, so that its color is never the only one. The name stands beside it, or in the label. */
defineProps<{ effect: WorkItem["status"]["effect"] }>();

const ICONS = {
  not_started: CircleDashed,
  in_progress: CircleDot,
  completed: CircleCheck,
  cancelled: CircleX,
};
</script>

<template>
  <component :is="ICONS[effect]" :data-effect="effect" class="shrink-0" aria-hidden="true" />
</template>
