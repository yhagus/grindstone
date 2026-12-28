<script setup lang="ts">
import { Plus } from "@lucide/vue";

import { customFieldMessages } from "~/messages/customFields";

/**
 * The options of a select, in the order in which people find them. `optionErrors` belong to the places
 * that the options had when the API refused them.
 */
const props = defineProps<{
  error?: string;
  optionErrors: ReadonlyMap<number, string>;
  hint?: string;
}>();
const options = defineModel<CustomFieldOption[]>({ required: true });

const messages = useMessages(customFieldMessages);
const list = useTemplateRef("list");
const errorId = useId();
const { isFull, add, change, remove, move, findRefusedPlace } = useEditableList(options, {
  most: MOST_FIELD_OPTIONS,
  start: () => startOption(FIRST_COLOR),
  readRefusal: () => props.optionErrors,
  frame: list,
  firstField: "option-name",
});

const items = computed(() =>
  options.value.map((option, index) => ({
    id: option.id,
    label: option.name.trim() || messages.value.definition.unnamedOption(index + 1),
    option,
  })),
);

function findError(optionId: string): string | undefined {
  return props.optionErrors.get(findRefusedPlace(optionId));
}
</script>

<template>
  <div ref="list" class="space-y-3">
    <ArrangeableList
      :title="messages.definition.options"
      :items="items"
      :empty="messages.definition.noOptions"
      @move="move"
    >
      <template #default="{ item }">
        <Button
          type="button"
          variant="outline"
          size="sm"
          class="touch-target"
          :aria-label="messages.definition.removeOptionNamed(item.label)"
          @click="remove(item.id)"
        >
          {{ messages.definition.removeOption }}
        </Button>
      </template>
      <template #below="{ item }">
        <div role="group" :aria-label="item.label" class="grid gap-4 py-3 sm:grid-cols-2">
          <TextField
            :model-value="item.option.name"
            :label="messages.definition.optionName"
            name="option-name"
            autocomplete="off"
            :error="findError(item.id)"
            @update:model-value="change(item.id, { name: $event })"
          />
          <ColorField
            :model-value="item.option.color"
            :label="messages.fields.color"
            name="option-color"
            :error="isColor(item.option.color) ? undefined : messages.fields.colorInvalid"
            @update:model-value="change(item.id, { color: $event })"
          />
        </div>
      </template>
    </ArrangeableList>
    <p v-if="hint" class="text-sm text-muted-foreground">{{ hint }}</p>
    <p v-if="error" :id="errorId" class="text-sm text-destructive">{{ error }}</p>
    <p v-if="isFull" class="text-sm">{{ messages.definition.optionsFull(MOST_FIELD_OPTIONS) }}</p>
    <Button
      type="button"
      variant="outline"
      size="sm"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isFull"
      :aria-invalid="error ? true : undefined"
      :aria-describedby="error ? errorId : undefined"
      @click="add"
    >
      <Plus aria-hidden="true" />
      {{ messages.definition.addOption }}
    </Button>
  </div>
</template>
