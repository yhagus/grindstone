<script setup lang="ts">
/**
 * Loads the names that the values of custom fields need, and shows nothing. `<WorkItemList>` has one while
 * `fields` are visible, because the rows know only IDs and would each ask for the names.
 */
const props = defineProps<{
  workspaceId: string;
  fields: readonly CustomField[];
  items: readonly WorkItem[];
}>();
const describe = defineModel<DescribeCustomValue>({ required: true });

const describeFieldValue = useFieldValueTexts(props.workspaceId);
const { nameReference } = useWorkItemReferences(props.workspaceId, () => {
  const keys = props.fields.filter(({ type }) => type === "work_items").map(({ key }) => key);
  return props.items.flatMap(({ customFields }) =>
    keys.flatMap((key) => listValueIds(readFieldValue(customFields?.[key] ?? null))),
  );
});

describe.value = (field, value) =>
  field.type === "work_items"
    ? listValueIds(value).map(nameReference).join(", ")
    : describeFieldValue(field, value);
</script>

<template>
  <span hidden />
</template>
