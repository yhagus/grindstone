<script setup lang="ts">
/** A dot in a color that the user chose. Always put the text that says the same beside it. */
defineProps<{ color: string }>();
</script>

<template>
  <span
    aria-hidden="true"
    class="inline-block size-3 shrink-0 rounded-full border border-foreground/30"
    :style="{ backgroundColor: color }"
  />
</template>
