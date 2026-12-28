<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { workItemFilterMessages } from "~/messages/workItemFilters";

/** Stands in the place of the work items while `<WorkItemQueryControls>` marks what the API refused. */
const messages = useMessages(workItemFilterMessages);
</script>

<template>
  <Alert variant="destructive">
    <CircleAlert aria-hidden="true" />
    <AlertDescription>{{ messages.refused }}</AlertDescription>
  </Alert>
</template>
