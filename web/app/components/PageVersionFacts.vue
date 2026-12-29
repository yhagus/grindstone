<script setup lang="ts">
import { pageVersionMessages } from "~/messages/pageVersions";

/** Where a version comes from and until when it stays. */
defineProps<{ version: PageVersion }>();

const messages = useMessages(pageVersionMessages);
const { formatDateTime } = useDates();
const { describeEnd } = usePageVersionTexts();
</script>

<template>
  <div class="space-y-1 text-sm">
    <p v-if="version.kind === 'recovered'" class="max-w-2xl">{{ messages.recovered }}</p>
    <ul class="flex flex-wrap gap-x-4 gap-y-1 text-muted-foreground">
      <li v-if="version.name">{{ messages.made(formatDateTime(version.createdAt)) }}</li>
      <li v-if="version.authors.length > 0" class="wrap-anywhere">
        {{ messages.authors(version.authors.map(({ name }) => name).join(", ")) }}
      </li>
      <li v-if="version.restoredFrom">
        {{ messages.restoredFrom(formatDateTime(version.restoredFrom.createdAt)) }}
      </li>
      <li>{{ describeEnd(version) }}</li>
    </ul>
  </div>
</template>
