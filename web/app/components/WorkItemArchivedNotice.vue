<script setup lang="ts">
import { Archive } from "@lucide/vue";

import { workItemTaskMessages } from "~/messages/workItemTasks";

/** Says that the open work item is archived and what that means. The button that ends it is in the header. */
defineProps<{ archivedAt: string }>();

const messages = useMessages(workItemTaskMessages);
const { formatDate } = useDates();
</script>

<template>
  <!-- It belongs to the page. Only what happens while it is open is an alert. -->
  <Alert role="note">
    <Archive aria-hidden="true" />
    <AlertTitle class="line-clamp-none">
      {{ messages.archived.title(formatDate(archivedAt)) }}
    </AlertTitle>
    <AlertDescription>
      <p>{{ messages.archived.detail }}</p>
    </AlertDescription>
  </Alert>
</template>
