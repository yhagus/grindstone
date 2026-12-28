<script setup lang="ts">
/** A property with a long list of choices: its value, which opens the list in the slot. */
defineProps<{ name: string; value: string }>();
const emit = defineEmits<{ close: [] }>();
defineSlots<{ default(): unknown }>();

const isOpen = ref(false);

function handleToggle(event: Event): void {
  isOpen.value = event.target instanceof HTMLDetailsElement && event.target.open;
  if (!isOpen.value) emit("close");
}
</script>

<template>
  <details class="rounded-md border border-input text-sm" @toggle="handleToggle">
    <summary class="touch-target cursor-pointer rounded-md px-3 py-2 wrap-anywhere">
      <span class="font-medium">{{ name }}:</span> {{ value }}
    </summary>
    <div v-if="isOpen" class="border-t p-3"><slot /></div>
  </details>
</template>
