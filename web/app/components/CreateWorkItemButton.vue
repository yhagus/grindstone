<script setup lang="ts">
import { SquarePen } from "@lucide/vue";

import { workItemCreationMessages } from "~/messages/workItemCreation";

/** Opens the form for a new work item, as an entry of a menu whose others are `<NavigationLinks>`. */
/** Sent before the form opens, for the menu to close and to take the focus back. */
const emit = defineEmits<{ open: [] }>();

const messages = useMessages(workItemCreationMessages);
const { openCreation } = useWorkItemCreation();

function handleClick(): void {
  emit("open");
  openCreation();
}
</script>

<template>
  <button
    type="button"
    aria-haspopup="dialog"
    class="flex touch-target w-full items-center gap-2.5 rounded-md px-2 py-1.5 text-left font-medium hover:bg-accent"
    @click="handleClick"
  >
    <SquarePen aria-hidden="true" class="size-4 shrink-0 text-muted-foreground" />
    {{ messages.menu }}
  </button>
</template>
