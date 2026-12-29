<script setup lang="ts">
import { CircleX } from "@lucide/vue";

import { recurringWorkItemMessages } from "~/messages/recurringWorkItems";

/** Says how many dates of a schedule failed, and leads to them. Nothing without any. */
defineProps<{ workspaceSlug: string; schedule: RecurringWorkItem }>();

const messages = useMessages(recurringWorkItemMessages);
</script>

<template>
  <NuxtLink
    v-if="schedule.failedOccurrences > 0"
    :to="{ path: toRecurringWorkItemPath(workspaceSlug, schedule.id), hash: `#${OCCURRENCES_ID}` }"
    :aria-label="`${messages.occurrences.failed(schedule.failedOccurrences)}: ${schedule.name}`"
    class="inline-flex touch-target min-h-5 shrink-0 items-center gap-1 rounded-sm bg-secondary py-0.5 pr-[6px] pl-1 text-xs font-medium text-destructive underline underline-offset-4"
  >
    <CircleX aria-hidden="true" class="size-4 shrink-0" />
    {{ messages.occurrences.failed(schedule.failedOccurrences) }}
  </NuxtLink>
</template>
