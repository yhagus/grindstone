<script setup lang="ts">
import { invitationMessages } from "~/messages/invitations";

/** Moves between `count` pages, the newest first. Shows nothing when there is only one. */
const props = defineProps<{ count: number }>();
const page = defineModel<number>({ required: true });

const messages = useMessages(invitationMessages);

// A disabled button would lose the focus, so the buttons stay enabled and do nothing at the ends.
function moveTo(target: number): void {
  if (target >= 1 && target <= props.count) page.value = target;
}
</script>

<template>
  <nav
    v-if="count > 1"
    :aria-label="messages.list.pages"
    class="flex flex-wrap items-center gap-4 text-sm"
  >
    <Button
      variant="outline"
      size="sm"
      class="aria-disabled:opacity-50"
      :aria-disabled="page <= 1"
      @click="moveTo(page - 1)"
    >
      {{ messages.list.newer }}
    </Button>
    <p role="status">{{ messages.list.pageOf(page, count) }}</p>
    <Button
      variant="outline"
      size="sm"
      class="aria-disabled:opacity-50"
      :aria-disabled="page >= count"
      @click="moveTo(page + 1)"
    >
      {{ messages.list.older }}
    </Button>
  </nav>
</template>
