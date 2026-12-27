<script setup lang="ts">
import { statusCategoryMessages } from "~/messages/statusCategories";

/** The name of a status category with its color, its flag and how reports count it, in words. */
defineProps<{ category: StatusCategoryContent }>();

const messages = useMessages(statusCategoryMessages);
</script>

<template>
  <span class="flex items-baseline gap-2">
    <ColorMark :color="category.color" />
    <span class="min-w-0">
      <span class="font-medium wrap-anywhere">{{ category.name }}</span>
      <span class="block text-sm font-normal text-muted-foreground">
        {{ messages.countsAs(messages.effects[category.effect]) }} ·
        {{ messages.flags[category.effect] }}
      </span>
    </span>
  </span>
</template>
