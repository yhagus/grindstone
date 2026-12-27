<script setup lang="ts">
import { accessManagementMessages } from "~/messages/accessManagement";

/** Leads to the other pages of a list, when it has several. */
const props = defineProps<{ page: number; pages: number }>();
const emit = defineEmits<{ go: [page: number] }>();

const messages = useMessages(accessManagementMessages);

function goTo(page: number): void {
  if (page >= 1 && page <= props.pages) emit("go", page);
}
</script>

<template>
  <nav
    v-if="pages > 1"
    :aria-label="messages.paging.name"
    class="flex flex-wrap items-center gap-3 text-sm"
  >
    <Button
      type="button"
      variant="outline"
      size="sm"
      class="aria-disabled:opacity-50"
      :aria-disabled="page === 1"
      @click="goTo(page - 1)"
    >
      {{ messages.paging.previous }}
    </Button>
    <p role="status">{{ messages.paging.position(page, pages) }}</p>
    <Button
      type="button"
      variant="outline"
      size="sm"
      class="aria-disabled:opacity-50"
      :aria-disabled="page === pages"
      @click="goTo(page + 1)"
    >
      {{ messages.paging.next }}
    </Button>
  </nav>
</template>
