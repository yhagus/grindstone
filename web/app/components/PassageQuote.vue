<script setup lang="ts">
/** A piece of the text of a page, as it was when somebody selected it. `label` says what it is. */
defineProps<{ quote: string; label: string }>();
defineSlots<{ default?(): unknown }>();
</script>

<template>
  <figure
    class="space-y-1 rounded-md border-l-2 border-theme-border bg-secondary px-3 py-2 text-sm"
  >
    <figcaption class="sr-only">{{ label }}</figcaption>
    <blockquote class="line-clamp-3 wrap-anywhere">{{ quote }}</blockquote>
    <slot />
  </figure>
</template>
