<script setup lang="ts">
import { Check } from "@lucide/vue";

import { pagePassageMessages } from "~/messages/pagePassages";

/** Which threads of a page to show: those of one state, and only the pinned ones of them. */
const state = defineModel<ThreadState>("state", { required: true });
const isPinned = defineModel<boolean>("pinned", { required: true });

const messages = useMessages(pagePassageMessages);
const chips = computed(() => [
  ...THREAD_STATES.map((name) => ({
    name,
    isOn: state.value === name,
    press: () => {
      state.value = name;
    },
  })),
  {
    name: "pinned" as const,
    isOn: isPinned.value,
    press: () => {
      isPinned.value = !isPinned.value;
    },
  },
]);
</script>

<template>
  <div role="group" :aria-label="messages.filters.title" class="flex flex-wrap gap-1">
    <Button
      v-for="{ name, isOn, press } in chips"
      :key="name"
      type="button"
      variant="outline"
      size="sm"
      class="touch-target rounded-2xl px-2 aria-pressed:border-theme-border aria-pressed:bg-theme-subtle aria-pressed:text-theme-text"
      :class="{ 'ml-2': name === 'pinned' }"
      :aria-pressed="isOn"
      @click="press"
    >
      <Check v-if="isOn" aria-hidden="true" />
      {{ messages.filters[name] }}
    </Button>
  </div>
</template>
