<script setup lang="ts">
/** The names of the labels of a work item, below `<WorkItemList>`. */
defineProps<{ labelIds: readonly string[] }>();

const { labels } = useWorkItemContext();
</script>

<template>
  <span class="inline-flex flex-wrap gap-1 empty:hidden">
    <template v-for="labelId in labelIds" :key="labelId">
      <span
        v-if="labels.get(labelId)"
        class="inline-flex min-w-0 items-center gap-1 rounded-sm border px-1.5 py-0.5 text-xs wrap-anywhere"
      >
        <ColorMark :color="labels.get(labelId)?.color ?? FIRST_COLOR" />{{
          labels.get(labelId)?.name
        }}
      </span>
    </template>
  </span>
</template>
