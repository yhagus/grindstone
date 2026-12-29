<script setup lang="ts">
import { FilePlus } from "@lucide/vue";

import { pageMessages } from "~/messages/pages";

/**
 * Opens the form for a new page, as an entry of a menu beside `<CreateWorkItemButton>`. It sends `open` before
 * that, for the menu to close and to take the focus back.
 */
const emit = defineEmits<{ open: [] }>();

const messages = useMessages(pageMessages);
const { openPageCreation } = usePageCreation();

function handleClick(): void {
  emit("open");
  openPageCreation();
}
</script>

<template>
  <button
    type="button"
    aria-haspopup="dialog"
    class="flex touch-target w-full items-center gap-2.5 rounded-md px-2 py-1.5 text-left font-medium hover:bg-accent"
    @click="handleClick"
  >
    <FilePlus aria-hidden="true" class="size-4 shrink-0 text-muted-foreground" />
    {{ messages.menu }}
  </button>
</template>
