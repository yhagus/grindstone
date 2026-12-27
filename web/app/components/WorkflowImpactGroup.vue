<script setup lang="ts">
/** One kind of thing that a change touches. The user can fold it, and a long one starts folded. */
const props = defineProps<{ title: string; count: number }>();
defineSlots<{ default(): unknown }>();

const MOST_UNFOLDED = 10;
/** Only the start: afterwards the user decides. */
const startsOpen = props.count <= MOST_UNFOLDED;
</script>

<template>
  <details :open="startsOpen">
    <summary class="cursor-pointer rounded-sm py-1 font-medium max-md:py-3 pointer-coarse:py-3">
      {{ title }}
    </summary>
    <ul class="divide-y border-y">
      <slot />
    </ul>
  </details>
</template>
