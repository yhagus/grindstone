<script setup lang="ts">
/** The name of a group, as a status where that is what groups the work items. */
defineProps<{ group: Pick<WorkItemGroup, "name" | "color" | "status"> }>();
</script>

<template>
  <WorkItemStatus v-if="group.status" :status="{ ...group.status, name: group.name }" />
  <span v-else class="inline-flex min-w-0 items-center gap-1.5 text-foreground">
    <ColorMark v-if="group.color" :color="group.color" />
    <span class="min-w-0 wrap-anywhere">{{ group.name }}</span>
  </span>
</template>
