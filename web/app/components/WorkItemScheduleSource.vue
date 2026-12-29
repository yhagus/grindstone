<script setup lang="ts">
import { workItemMessages } from "~/messages/workItems";

/** Says for which date of which schedule a work item was created. Only whoever manages the schedule gets a link. */
defineProps<{ workspaceSlug: string; source: NonNullable<WorkItem["sourceSchedule"]> }>();

const messages = useMessages(workItemMessages);
const { formatLocalDateTime } = useDates();
</script>

<template>
  <p class="text-sm wrap-anywhere text-muted-foreground">
    {{ messages.details.fromSchedule }}
    <NuxtLink
      v-if="source.id"
      :to="toRecurringWorkItemPath(workspaceSlug, source.id)"
      class="inline-flex touch-target items-center rounded-sm font-medium underline underline-offset-4"
    >
      {{ source.name }}
    </NuxtLink>
    <span v-else class="font-medium">{{ source.name }}</span>
    {{ messages.details.scheduledFor(formatLocalDateTime(source.localTime), source.utcOffset) }}
  </p>
</template>
