<script setup lang="ts">
import { inboxMessages } from "~/messages/inbox";

/** How many unread notifications are behind a link that holds this. Nothing, while there are none. */
defineProps<{ count?: number }>();

const MOST_SHOWN = 99;

const messages = useMessages(inboxMessages);
</script>

<template>
  <span
    v-if="count"
    class="relative inline-flex h-4 min-w-4 shrink-0 items-center justify-center rounded-full bg-notification px-1 text-[0.625rem] font-semibold text-white tabular-nums"
  >
    <span aria-hidden="true">{{ count > MOST_SHOWN ? `${MOST_SHOWN}+` : count }}</span>
    <span class="sr-only">{{ messages.unread(count) }}</span>
  </span>
</template>
