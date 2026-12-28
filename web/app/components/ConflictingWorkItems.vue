<script setup lang="ts">
import { cycleMessages } from "~/messages/cycles";

/**
 * Names the work items for which the API refused something, because another active cycle has them. Of hidden
 * ones, it says only how many there are. Another error shows nothing here.
 */
const props = defineProps<{ error: unknown }>();

const messages = useMessages(cycleMessages);
const conflicts = computed(() => findConflictingItems(props.error));
</script>

<template>
  <ul v-if="conflicts" class="list-disc space-y-1 pl-5 text-foreground">
    <li v-for="item in conflicts.items" :key="item.id" class="wrap-anywhere">
      {{ nameWorkItem(item) }}
    </li>
    <li v-if="conflicts.total > conflicts.items.length">
      {{ messages.conflicts.more(conflicts.total - conflicts.items.length) }}
    </li>
    <li v-if="conflicts.hiddenCount > 0">{{ messages.conflicts.hidden(conflicts.hiddenCount) }}</li>
  </ul>
</template>
