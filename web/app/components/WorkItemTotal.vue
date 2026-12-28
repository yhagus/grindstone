<script setup lang="ts">
import { workItemMessages } from "~/messages/workItems";

/** How many work items a query found. */
defineProps<{ total: number }>();

const messages = useMessages(workItemMessages);
</script>

<template>
  <p v-if="total > 0" role="status" class="text-sm text-muted-foreground">
    {{ messages.list.total(total) }}
  </p>
</template>
