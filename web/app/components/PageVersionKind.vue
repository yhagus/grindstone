<script setup lang="ts">
import { Clock, History, LifeBuoy, Tag } from "@lucide/vue";
import type { Component } from "vue";

import { pageVersionMessages } from "~/messages/pageVersions";

/** How a version came about, as a word with a picture. */
defineProps<{ kind: PageVersion["kind"] }>();

const ICONS: Record<PageVersion["kind"], Component> = {
  automatic: Clock,
  named: Tag,
  restored: History,
  recovered: LifeBuoy,
};
const messages = useMessages(pageVersionMessages);
</script>

<template>
  <span
    class="inline-flex h-5 items-center gap-1 rounded-sm px-1.5 text-xs font-medium"
    :class="kind === 'recovered' ? 'bg-warning-subtle text-warning' : 'bg-secondary'"
  >
    <component :is="ICONS[kind]" aria-hidden="true" class="size-3.5" />{{ messages.kinds[kind] }}
  </span>
</template>
