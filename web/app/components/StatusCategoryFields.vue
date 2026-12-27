<script setup lang="ts">
import { statusCategoryMessages } from "~/messages/statusCategories";

/**
 * The fields of a status category. `stored` holds what the API has now for each field where that differs
 * from the edit of the user after a conflict.
 */
const props = defineProps<{
  nameError?: string;
  colorError?: string;
  stored?: Partial<StatusCategoryContent>;
}>();
const content = defineModel<StatusCategoryContent>({ required: true });

const messages = useMessages(statusCategoryMessages);

const nameHint = computed(() => describeStored(props.stored?.name));
const colorHint = computed(
  () => describeStored(props.stored?.color) ?? messages.value.fields.colorHint,
);
const effectHint = computed(() => {
  const effect = props.stored?.effect;
  return (
    describeStored(effect && messages.value.effects[effect]) ?? messages.value.fields.effectHint
  );
});

function describeStored(value: string | undefined): string | undefined {
  return value === undefined ? undefined : messages.value.edit.storedNow(value);
}

function change(edits: Partial<StatusCategoryContent>): void {
  content.value = { ...content.value, ...edits };
}
</script>

<template>
  <div class="space-y-5">
    <TextField
      :model-value="content.name"
      :label="messages.fields.name"
      name="category-name"
      autocomplete="off"
      :hint="nameHint"
      :error="nameError"
      @update:model-value="change({ name: $event })"
    />
    <ColorField
      :model-value="content.color"
      :label="messages.fields.color"
      name="category-color"
      :hint="colorHint"
      :error="colorError"
      @update:model-value="change({ color: $event })"
    />
    <ChoiceGroup
      :model-value="content.effect"
      :name="messages.fields.effect"
      :options="messages.effects"
      :hint="effectHint"
      @update:model-value="change({ effect: $event })"
    />
  </div>
</template>
