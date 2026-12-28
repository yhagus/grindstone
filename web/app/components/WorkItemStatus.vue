<script setup lang="ts">
import { statusCategoryMessages } from "~/messages/statusCategories";

defineProps<{ status: WorkItem["status"]; hasEffect?: boolean }>();
const messages = useMessages(statusCategoryMessages);
</script>

<template>
  <span class="inline-flex min-w-0 flex-col items-start gap-1">
    <span
      class="inline-flex min-h-5 max-w-full items-center gap-1 rounded-sm py-0.5 pr-[6px] pl-1 text-xs font-medium uppercase"
      :class="{ 'bg-secondary text-foreground': status.effect === 'not_started' }"
      :style="
        status.effect === 'not_started'
          ? undefined
          : { backgroundColor: status.color, color: findInk(status.color) }
      "
    >
      <StatusEffectIcon :effect="status.effect" class="size-4" />
      <span class="min-w-0 wrap-anywhere">{{ status.name }}</span>
    </span>
    <span v-if="hasEffect" class="text-muted-foreground">
      {{ messages.countsAs(messages.effects[status.effect]) }}
    </span>
  </span>
</template>
