<script setup lang="ts">
/** Draws how much of a set of work items is completed or in progress. Something beside it says the same in words. */
const props = defineProps<{ progress: ItemProgress }>();

const wanted = computed(() => countWantedItems(props.progress));

function toShare(count: number): string {
  return `${(count / wanted.value) * 100}%`;
}
</script>

<template>
  <div
    v-if="wanted > 0"
    aria-hidden="true"
    class="flex h-2 gap-0.5 overflow-hidden rounded-full bg-pressed"
  >
    <span
      v-if="progress.completed > 0"
      class="bg-success"
      :style="{ width: toShare(progress.completed) }"
    />
    <span
      v-if="progress.inProgress > 0"
      class="bg-theme"
      :style="{ width: toShare(progress.inProgress) }"
    />
  </div>
</template>
