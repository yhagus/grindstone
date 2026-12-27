<script setup lang="ts">
import { statusCategoryMessages } from "~/messages/statusCategories";

/** The fields of a status category: those of every catalog entry, and how reports count it. */
const props = defineProps<{
  content: StatusCategoryContent;
  errors: Partial<Record<string, string>>;
  stored?: Partial<StatusCategoryContent>;
}>();
const emit = defineEmits<{ change: [edits: Partial<StatusCategoryContent>] }>();

const messages = useMessages(statusCategoryMessages);

const effectHint = computed(() => {
  const effect = props.stored?.effect;
  return effect
    ? messages.value.edit.storedNow(messages.value.effects[effect])
    : messages.value.fields.effectHint;
});
</script>

<template>
  <div class="space-y-5">
    <CatalogFields
      :content="content"
      :texts="messages"
      :errors="errors"
      :stored="stored"
      @change="emit('change', $event)"
    />
    <ChoiceGroup
      :model-value="content.effect"
      :name="messages.fields.effect"
      :options="messages.effects"
      :hint="effectHint"
      @update:model-value="emit('change', { effect: $event })"
    />
  </div>
</template>
