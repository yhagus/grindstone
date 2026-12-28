<script setup lang="ts">
import type {
  WorkItemLayoutControl,
  WorkItemLayoutProps,
  WorkItemPlace,
} from "~/utils/workItemLayouts";

/** Shows `<WorkItemGantt>`, which starts anew with another field to group by. */
const props = defineProps<WorkItemLayoutProps>();
const emit = defineEmits<{
  shown: [places: readonly WorkItemPlace[]];
  failed: [error: unknown];
  refused: [fields: readonly string[]];
}>();
/** Nothing fills `empty`, because work items can be on other days. */
defineSlots<{ failure(): unknown; empty(): unknown }>();

const gantt = useTemplateRef<WorkItemLayoutControl>("gantt");
defineExpose(passLayoutControl(() => gantt.value));
</script>

<template>
  <WorkItemGantt
    v-bind="props"
    :key="groupBy"
    ref="gantt"
    @shown="emit('shown', $event)"
    @failed="emit('failed', $event)"
    @refused="emit('refused', $event)"
  >
    <template #failure><slot name="failure" /></template>
  </WorkItemGantt>
</template>
