<script setup lang="ts">
import { estimationMessages } from "~/messages/estimation";

/**
 * The name, the kind and the values of an estimation scale. With `isExisting`, the kind is fixed. `stored`
 * holds what the API has now for each edited part that somebody else changed too, and `refusal` is why it
 * refused the form last.
 */
const props = defineProps<{
  content: EstimationScaleContent;
  errors: Partial<Record<string, string>>;
  refusal: unknown;
  stored?: Partial<EstimationScaleContent>;
  isExisting: boolean;
}>();
const emit = defineEmits<{ change: [edits: Partial<EstimationScaleContent>] }>();

const messages = useMessages(estimationMessages);

const storedValues = computed(() => {
  const values = props.stored?.values;
  return values && messages.value.texts.edit.storedNow(values.map(({ label }) => label).join(", "));
});
</script>

<template>
  <div class="space-y-5">
    <CatalogFields
      :content="{ name: content.name }"
      :texts="messages.texts"
      :errors="errors"
      :stored="stored"
      @change="emit('change', $event)"
    />
    <p v-if="isExisting" class="text-sm text-muted-foreground">
      {{ messages.kindFixed(messages.kinds[content.kind]) }}
    </p>
    <SelectField
      v-else
      :model-value="content.kind"
      :name="messages.kind"
      :options="messages.kinds"
      :hint="messages.kindHint"
      @update:model-value="emit('change', { kind: $event })"
    />
    <EstimationValues
      :model-value="content.values"
      :kind="content.kind"
      :refusal="refusal"
      :stored="storedValues"
      @update:model-value="emit('change', { values: $event })"
    />
  </div>
</template>
