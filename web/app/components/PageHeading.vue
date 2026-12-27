<script setup lang="ts">
/** The heading of a page of administration. `detail` says what it is for. More of that can follow. */
defineProps<{ title: string; detail: string }>();
defineSlots<{ default?(): unknown }>();
</script>

<template>
  <div class="space-y-2">
    <h1 class="text-3xl font-semibold tracking-tight">{{ title }}</h1>
    <p class="text-muted-foreground">{{ detail }}</p>
    <slot />
  </div>
</template>
