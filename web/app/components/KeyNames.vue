<script setup lang="ts">
/** The keys to press together, as they are written on the keyboard. */
defineProps<{ keys: string[] }>();
</script>

<template>
  <span class="inline-flex shrink-0 gap-1">
    <kbd
      v-for="key in keys"
      :key="key"
      class="grid h-5 min-w-5 place-items-center rounded-sm border bg-muted px-1 font-sans text-xs font-medium text-muted-foreground"
    >
      {{ key }}
    </kbd>
  </span>
</template>
