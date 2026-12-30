<script setup lang="ts">
import { Globe, GlobeLock, Lock, TriangleAlert } from "@lucide/vue";
import type { Component } from "vue";

import { publicationMessages } from "~/messages/publications";

/**
 * Who can read something besides its members, as a word with a picture. A compact one shows the picture alone, for a
 * place without room for the word, which screen readers still get.
 */
defineProps<{ status: PublicationStatus; isCompact?: boolean }>();

const ICONS: Record<PublicationStatus, Component> = {
  unpublished: Lock,
  open: Globe,
  switchedOff: GlobeLock,
  closed: TriangleAlert,
};
const COLORS: Record<PublicationStatus, string> = {
  unpublished: "border-transparent bg-secondary",
  open: "border-theme-border bg-theme-subtle text-theme-text",
  switchedOff: "border-transparent bg-secondary",
  closed: "border-transparent bg-warning-subtle text-warning",
};
const messages = useMessages(publicationMessages);
</script>

<template>
  <span v-if="isCompact" class="inline-flex shrink-0">
    <component
      :is="ICONS[status]"
      aria-hidden="true"
      class="size-3.5"
      :class="{ 'text-theme-text': status === 'open', 'text-warning': status === 'closed' }"
    />
    <span class="sr-only">({{ messages.statuses[status] }})</span>
  </span>
  <span
    v-else
    class="inline-flex h-6 items-center gap-1 rounded-2xl border px-[6px] text-xs font-medium"
    :class="COLORS[status]"
  >
    <component :is="ICONS[status]" aria-hidden="true" class="size-3.5 shrink-0" />{{
      messages.statuses[status]
    }}
  </span>
</template>
