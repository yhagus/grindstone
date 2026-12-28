<script setup lang="ts">
import { workItemViewMessages } from "~/messages/workItemViews";

/** How many work items a group has, beside its name. */
defineProps<{ count: number }>();

const messages = useMessages(workItemViewMessages);
</script>

<template>
  <span
    class="shrink-0 text-xs font-medium text-[color:var(--count,var(--muted-foreground))] tabular-nums"
  >
    <span aria-hidden="true">{{ count }}</span>
    <span class="sr-only">{{ messages.groupBy.count(count) }}</span>
  </span>
</template>
