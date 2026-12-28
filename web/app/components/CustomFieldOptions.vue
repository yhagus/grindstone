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
const isFull = computed(() => options.value.length >= MOST_FIELD_OPTIONS);

const items = computed(() =>
  options.value.map((option, index) => ({
    id: option.id,
    label: option.name.trim() || messages.value.definition.unnamedOption(index + 1),
    option,
  })),
);

/** The IDs of the options in the order that the API refused, because the user can move them since. */
const refusedIds = shallowRef<string[]>([]);
watch(
  () => props.optionErrors,
  () => {
    refusedIds.value = options.value.map(({ id }) => id);
  },
  // Before the errors show, and with the options that were sent.
  { immediate: true, flush: "sync" },
);

function findError(optionId: string): string | undefined {
  return props.optionErrors.get(refusedIds.value.indexOf(optionId));
}

async function add(): Promise<void> {
  if (isFull.value) return;
  options.value = [...options.value, startOption(FIRST_COLOR)];
  await nextTick();
  const names = list.value?.querySelectorAll<HTMLInputElement>("input[name='option-name']");
  names?.item(names.length - 1).focus();
}

function change(optionId: string, edits: Partial<CustomFieldOption>): void {
  options.value = options.value.map((option) =>
    option.id === optionId ? { ...option, ...edits } : option,
  );
}

function remove(optionId: string): void {
  options.value = options.value.filter(({ id }) => id !== optionId);
}

function move(optionId: string, step: -1 | 1): void {
  const arranged = [...options.value];
  const from = arranged.findIndex(({ id }) => id === optionId);
  const moved = arranged.splice(from, 1);
  arranged.splice(from + step, 0, ...moved);
  options.value = arranged;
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
    <p v-if="error" class="text-sm text-destructive">{{ error }}</p>
    <p v-if="isFull" class="text-sm">{{ messages.definition.optionsFull(MOST_FIELD_OPTIONS) }}</p>
    <Button
      type="button"
      variant="outline"
      size="sm"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isFull"
      :aria-invalid="error ? true : undefined"
      @click="add"
    >
      <Plus aria-hidden="true" />
      {{ messages.definition.addOption }}
    </Button>
  </div>
</template>
