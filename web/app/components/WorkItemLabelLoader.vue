<script setup lang="ts">
/**
 * Loads the labels that the work items of a place can have, and shows nothing. `<WorkItemList>` has one while
 * labels are visible, because the rows know only their IDs and would each ask for the names.
 */
const props = defineProps<{ workspaceId: string; place: QueryPlace }>();
const labels = defineModel<ReadonlyMap<string, FieldChoice>>({ required: true });

const { choices } = useQueryFieldChoices(props.workspaceId, props.place, {
  key: "labels",
  kind: "choice",
  canBeEmpty: true,
  canSort: true,
  canGroup: true,
});
watch(
  choices,
  (current) => {
    labels.value = new Map(current?.map((label) => [label.value, label]));
  },
  { immediate: true },
);
</script>

<template>
  <span hidden />
</template>
