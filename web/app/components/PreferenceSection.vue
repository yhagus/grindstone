<script setup lang="ts">
/** One part of the preferences, under its title. */
defineProps<{ title: string }>();
defineSlots<{ default(): unknown }>();

const titleId = useId();
</script>

<template>
  <section :aria-labelledby="titleId" class="min-w-0 space-y-5 border-t pt-5">
    <h3 :id="titleId" class="font-semibold">{{ title }}</h3>
    <slot />
  </section>
</template>
