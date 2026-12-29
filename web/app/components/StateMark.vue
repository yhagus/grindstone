<script setup lang="ts">
import type { Component } from "vue";

/** A state of an automation rule, of a run or of an approval, with an icon and words, so that no color says it alone. */
defineProps<{ icon: Component; text: string; colors: string; isInProgress?: boolean }>();
</script>

<template>
  <span
    class="inline-flex min-h-5 items-center gap-1 rounded-sm py-0.5 pr-[6px] pl-1 text-xs font-medium"
    :class="colors"
  >
    <component
      :is="icon"
      aria-hidden="true"
      class="size-4 shrink-0"
      :class="{ 'motion-safe:animate-spin': isInProgress }"
    />{{ text }}
  </span>
</template>
