<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { workItemFilterMessages } from "~/messages/workItemFilters";

/** Says that the address has a filter that nobody can read, see `useWorkItemQueryAddress()`. */
const emit = defineEmits<{ drop: [] }>();

const messages = useMessages(workItemFilterMessages);
</script>

<template>
  <Alert>
    <CircleAlert aria-hidden="true" />
    <AlertDescription class="space-y-2">
      <p>{{ messages.unreadable }}</p>
      <Button type="button" variant="outline" class="touch-target" @click="emit('drop')">
        {{ messages.dropUnreadable }}
      </Button>
    </AlertDescription>
  </Alert>
</template>
