<script setup lang="ts">
import { workItemMoveMessages } from "~/messages/workItemMoves";

/** Shows the values that the user entered for a move that they may no longer make, until they discard them. */
const props = defineProps<{ workspaceId: string; values: MoveDecisions["values"] }>();
const emit = defineEmits<{ discard: [] }>();

const messages = useMessages(workItemMoveMessages);
const describeFieldValue = useFieldValueTexts(props.workspaceId);
const { entries: customFields } = useCustomFields(props.workspaceId);

const entered = computed(() =>
  (customFields.value ?? []).flatMap((field) => {
    const value = props.values[field.key] ?? null;
    return value === null ? [] : [{ field, value }];
  }),
);
const { nameReference } = useWorkItemReferences(props.workspaceId, () =>
  entered.value.flatMap(({ field, value }) =>
    field.type === "work_items" ? listValueIds(value) : [],
  ),
);
const input = computed(() =>
  entered.value.map(({ field, value }) => `${field.name}: ${describe(field, value)}`).join("\n"),
);

function describe(field: CustomField, value: CustomFieldValue): string {
  if (field.type === "work_items") return listValueIds(value).map(nameReference).join(", ");
  return describeFieldValue(field, value) ?? "";
}
</script>

<template>
  <LostInput
    :detail="messages.lostInput"
    :input="input"
    :discard-label="messages.discardInput"
    @discard="emit('discard')"
  />
</template>
