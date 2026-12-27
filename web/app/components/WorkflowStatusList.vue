<script setup lang="ts">
import { workflowMessages } from "~/messages/workflows";

/** The statuses of a workflow in their order, without controls. */
defineProps<{ statuses: readonly WorkflowStatus[]; categories?: readonly StatusCategory[] }>();

const messages = useMessages(workflowMessages);
</script>

<template>
  <ol v-if="statuses.length > 0" class="divide-y border-y">
    <li v-for="status in statuses" :key="status.id" class="py-3">
      <WorkflowStatusLabel :status="status" :categories="categories" />
    </li>
  </ol>
  <p v-else class="text-sm text-muted-foreground">{{ messages.status.empty }}</p>
</template>
