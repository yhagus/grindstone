<script setup lang="ts">
/** The name of a catalog entry with its icon in its color, or a dot without an icon, and its description. */
defineProps<{ entry: CatalogContent; iconKind?: IconKind }>();
</script>

<template>
  <span class="flex items-start gap-2">
    <span v-if="iconKind || entry.color" class="flex h-lh shrink-0 items-center">
      <component
        :is="findTreeIcon(iconKind, entry.icon)"
        v-if="iconKind"
        aria-hidden="true"
        class="size-4"
        :style="{ color: entry.color }"
      />
      <ColorMark v-else-if="entry.color" :color="entry.color" />
    </span>
    <span class="min-w-0">
      <span class="font-medium wrap-anywhere">{{ entry.name }}</span>
      <span
        v-if="entry.description"
        class="block text-sm font-normal wrap-anywhere whitespace-pre-line text-muted-foreground"
        >{{ entry.description }}</span
      >
    </span>
  </span>
</template>
