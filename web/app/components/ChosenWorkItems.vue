<script setup lang="ts">
import { workItemMoveMessages } from "~/messages/workItemMoves";

/** Names the work items that an action on several of them is about, because they can be out of sight. */
defineProps<{ items: readonly WorkItem[] }>();

const messages = useMessages(workItemMoveMessages);
</script>

<template>
  <p v-if="items.length === 1" class="text-sm wrap-anywhere">
    <template v-for="item in items" :key="item.id">{{ nameWorkItem(item) }}</template>
  </p>
  <details v-else-if="items.length > 1" class="text-sm">
    <summary class="cursor-pointer rounded-sm py-1 font-medium max-md:py-3 pointer-coarse:py-3">
      {{ messages.chosenItems(items.length) }}
    </summary>
    <ul class="divide-y border-y">
      <li v-for="item in items" :key="item.id" class="py-2 wrap-anywhere">
        {{ nameWorkItem(item) }}
      </li>
    </ul>
  </details>
</template>
