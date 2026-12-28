<script setup lang="ts">
import { CircleDashed, CircleCheck, CircleX, CircleDot } from "@lucide/vue";

import { statusCategoryMessages } from "~/messages/statusCategories";

const icons = {
  not_started: CircleDashed,
  in_progress: CircleDot,
  completed: CircleCheck,
  cancelled: CircleX,
};
const props = defineProps<{ status: WorkItem["status"]; hasEffect?: boolean }>();
const messages = useMessages(statusCategoryMessages);

// Use white only when it reaches 4.5:1 on the user-defined fill.
const ink = computed(() => {
  const luminance = colorLuminance(props.status.color);
  if (luminance <= 1.05 / 4.5 - 0.05) return "#fff";
  return luminance >= 0.25 ? "#202020" : "#000";
});
</script>

<template>
  <span class="inline-flex min-w-0 flex-col items-start gap-1">
    <span
      class="inline-flex min-h-5 max-w-full items-center gap-1 rounded-sm py-0.5 pr-[6px] pl-1 text-xs font-medium uppercase"
      :class="{ 'bg-secondary text-foreground': status.effect === 'not_started' }"
      :style="
        status.effect === 'not_started' ? undefined : { backgroundColor: status.color, color: ink }
      "
    >
      <component :is="icons[status.effect]" aria-hidden="true" class="size-4 shrink-0" />
      <span class="min-w-0 wrap-anywhere">{{ status.name }}</span>
    </span>
    <span v-if="hasEffect" class="text-muted-foreground">
      {{ messages.countsAs(messages.effects[status.effect]) }}
    </span>
  </span>
</template>
