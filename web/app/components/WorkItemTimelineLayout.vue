<script setup lang="ts">
import type {
  WorkItemLayoutControl,
  WorkItemLayoutProps,
  WorkItemPlace,
} from "~/utils/workItemLayouts";

/**
 * Shows `<WorkItemTimeline>` by the chosen field, or else by the assignees. It starts anew with another field.
 */
const props = defineProps<WorkItemLayoutProps>();
const emit = defineEmits<{
  shown: [places: readonly WorkItemPlace[]];
  failed: [error: unknown];
  refused: [fields: readonly string[]];
}>();
/** Nothing fills `empty`, because work items can be on other days. */
defineSlots<{ failure(): unknown; empty(): unknown }>();

/** Whether the user may view the assignees of no work item. All of them are in the row without a value then. */
const isDefaultRefused = ref(false);
const resourceKey = computed(
  () => props.groupBy || (isDefaultRefused.value ? "" : DEFAULT_GROUPS.timeline),
);

function handleFailure(error: unknown): void {
  const isAboutGroups = readQueryProblems(error)?.groupBy ?? false;
  if (isAboutGroups && !props.groupBy) isDefaultRefused.value = true;
  else emit("failed", error);
}

const timeline = useTemplateRef<WorkItemLayoutControl>("timeline");
defineExpose(passLayoutControl(() => timeline.value));
</script>

<template>
  <WorkItemTimeline
    v-bind="props"
    :key="resourceKey"
    ref="timeline"
    :group-by="resourceKey"
    @shown="emit('shown', $event)"
    @failed="handleFailure"
    @refused="emit('refused', $event)"
  >
    <template #failure><slot name="failure" /></template>
  </WorkItemTimeline>
</template>
