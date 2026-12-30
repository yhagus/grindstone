<script setup lang="ts">
import { Globe, GlobeLock, Lock, TriangleAlert } from "@lucide/vue";
import type { Component } from "vue";

import { publicationMessages } from "~/messages/publications";

/** Who can read something besides its members, as a word with a picture. */
defineProps<{ status: PublicationStatus }>();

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
  <span
    class="inline-flex h-6 items-center gap-1 rounded-2xl border px-[6px] text-xs font-medium"
    :class="COLORS[status]"
  >
    <component :is="ICONS[status]" aria-hidden="true" class="size-3.5 shrink-0" />{{
      messages.statuses[status]
    }}
  </span>
</template>
