<script setup lang="ts">
/** Gives the slot the field that groups a Board, and its columns. Key this by the field. */
const props = defineProps<{ workspaceId: string; place: QueryPlace; fieldKey: string }>();
defineSlots<{
  default(props: { field: QueryField | undefined; expectedValues: readonly string[] }): unknown;
}>();

const { field, expectedValues } = useBoardField(props.workspaceId, props.place, props.fieldKey);
</script>

<template>
  <slot :field="field" :expected-values="expectedValues" />
</template>
