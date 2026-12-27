<script setup lang="ts">
import { statusCategoryMessages } from "~/messages/statusCategories";

/** The status of a work item, with how reports count it in words when `hasEffect`. */
defineProps<{ status: WorkItem["status"]; hasEffect?: boolean }>();

const messages = useMessages(statusCategoryMessages);
</script>

<template>
  <span class="inline-flex items-baseline gap-2">
    <ColorMark :color="status.color" />
    <span class="min-w-0 wrap-anywhere">
      {{ status.name }}
      <span v-if="hasEffect" class="block text-muted-foreground">
        {{ messages.countsAs(messages.effects[status.effect]) }}
      </span>
    </span>
  </span>
</template>
