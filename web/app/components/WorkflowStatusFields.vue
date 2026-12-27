<script setup lang="ts">
import { statusCategoryMessages } from "~/messages/statusCategories";
import { workflowMessages } from "~/messages/workflows";

/**
 * The fields of a status. `stored` holds what the API has now for a field that somebody else changed too.
 */
const props = defineProps<{
  categories: readonly StatusCategory[];
  errors: StatusFieldErrors;
  stored?: Partial<WorkflowStatusContent>;
}>();
const content = defineModel<WorkflowStatusContent>({ required: true });

const messages = useMessages(workflowMessages);
const categoryMessages = useMessages(statusCategoryMessages);

const categoryNames = computed<Record<string, string>>(() =>
  Object.fromEntries(
    props.categories.map(({ id, name, effect }) => [
      id,
      `${name} (${categoryMessages.value.effects[effect]})`,
    ]),
  ),
);

const nameHint = computed(() => describeStored(props.stored?.name));
const colorHint = computed(
  () => describeStored(props.stored?.color) ?? categoryMessages.value.fields.colorHint,
);
const categoryHint = computed(() => {
  const storedId = props.stored?.categoryId;
  return (
    describeStored(storedId && categoryNames.value[storedId]) ?? messages.value.status.categoryHint
  );
});

function describeStored(value: string | undefined): string | undefined {
  return value === undefined ? undefined : messages.value.storedNow(value);
}

function change(edits: Partial<WorkflowStatusContent>): void {
  content.value = { ...content.value, ...edits };
}
</script>

<template>
  <div class="space-y-5">
    <TextField
      :model-value="content.name"
      :label="messages.fields.name"
      name="status-name"
      autocomplete="off"
      :hint="nameHint"
      :error="errors.name"
      @update:model-value="change({ name: $event })"
    />
    <ColorField
      :model-value="content.color"
      :label="categoryMessages.fields.color"
      name="status-color"
      :hint="colorHint"
      :error="errors.color"
      @update:model-value="change({ color: $event })"
    />
    <SelectField
      :model-value="content.categoryId"
      :name="messages.status.category"
      :options="categoryNames"
      :hint="categoryHint"
      :error="errors.categoryId"
      @update:model-value="change({ categoryId: $event })"
    />
  </div>
</template>
