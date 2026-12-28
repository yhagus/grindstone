<script setup lang="ts">
import { customFieldMessages } from "~/messages/customFields";

/**
 * The definition of a custom field. The key follows the name until the user enters another one. With
 * `isExisting`, the key and the type are fixed. `stored` holds what the API has now for each edited part
 * that somebody else changed too, and `refusal` is why it refused the form last.
 */
const props = defineProps<{
  content: CustomFieldContent;
  errors: Partial<Record<string, string>>;
  refusal: unknown;
  stored?: Partial<CustomFieldContent>;
  isExisting?: boolean;
  /** The keys that a new field cannot have, because another one does. */
  takenKeys?: readonly string[];
}>();
const emit = defineEmits<{ change: [edits: Partial<CustomFieldContent>] }>();

const { locale } = useLocale();
const messages = useMessages(customFieldMessages);
const { fields: definitionErrors, options: optionErrors } = useCustomFieldErrors(
  () => props.refusal,
  () => props.content.key,
);

const currencies = computed<Record<string, string>>(() => ({
  "": messages.value.definition.chooseCurrency,
  ...nameCurrencies(locale.value, props.content.currency),
}));
const decimals = computed<Record<string, string>>(() =>
  Object.fromEntries(
    Array.from({ length: MOST_DECIMALS + 1 }, (_, amount) => [
      amount,
      messages.value.value.decimals(amount),
    ]),
  ),
);
/** The API leaves the number out while the field allows as many as there can be. */
const chosenDecimals = computed({
  get: () => props.content.decimals || String(MOST_DECIMALS),
  set: (chosen) => emit("change", { decimals: chosen }),
});
const storedDecimals = computed(() => {
  const amount = props.stored?.decimals;
  return describeStored(amount === undefined ? undefined : decimals.value[amount || MOST_DECIMALS]);
});
const storedOptions = computed(() => {
  const options = props.stored?.options;
  return options && describeStored(options.map(({ name }) => name).join(", "));
});

function describeStored(value: string | undefined): string | undefined {
  return value === undefined ? undefined : messages.value.edit.storedNow(value);
}

/** The slot of a catalog also changes its general fields, such as the name. */
function handleGeneralChange(edits: Partial<CatalogContent>): void {
  const { name } = edits;
  const { takenKeys = [], content } = props;
  const isKeySuggested = content.key === suggestFieldKey(content.name, takenKeys);
  const suggestion =
    name !== undefined && !props.isExisting && isKeySuggested
      ? { key: suggestFieldKey(name, takenKeys) }
      : undefined;
  emit("change", { ...edits, ...suggestion });
}
</script>

<template>
  <div class="space-y-5">
    <CatalogFields
      :content="content"
      :texts="messages"
      :errors="errors"
      :stored="stored"
      @change="handleGeneralChange"
    />
    <p v-if="isExisting" class="text-sm text-muted-foreground">{{ messages.definition.fixed }}</p>
    <template v-else>
      <TextField
        :model-value="content.key"
        :label="messages.definition.key"
        name="field-key"
        autocapitalize="none"
        autocomplete="off"
        spellcheck="false"
        :hint="messages.definition.keyHint"
        :error="definitionErrors.key"
        @update:model-value="emit('change', { key: $event.trim() })"
      />
      <SelectField
        :model-value="content.type"
        :name="messages.definition.type"
        :options="messages.types"
        :hint="messages.definition.typeHint"
        @update:model-value="emit('change', { type: $event })"
      />
    </template>

    <CustomFieldOptions
      v-if="hasOptions(content.type)"
      :model-value="content.options"
      :error="definitionErrors.options"
      :option-errors="optionErrors"
      :hint="storedOptions"
      @update:model-value="emit('change', { options: $event })"
    />
    <template v-if="isNumeric(content.type)">
      <SelectField
        v-if="content.type === 'currency'"
        :model-value="content.currency"
        :name="messages.definition.currency"
        :options="currencies"
        :hint="describeStored(stored?.currency)"
        :error="definitionErrors.currency"
        @update:model-value="emit('change', { currency: $event })"
      />
      <SelectField
        v-model="chosenDecimals"
        :name="messages.definition.decimals"
        :options="decimals"
        :hint="storedDecimals"
      />
      <TextField
        :model-value="content.min"
        :label="messages.definition.min"
        name="field-min"
        inputmode="decimal"
        autocomplete="off"
        :hint="describeStored(stored?.min) ?? messages.definition.limitHint"
        :error="definitionErrors.min"
        @update:model-value="emit('change', { min: $event })"
      />
      <TextField
        :model-value="content.max"
        :label="messages.definition.max"
        name="field-max"
        inputmode="decimal"
        autocomplete="off"
        :hint="describeStored(stored?.max) ?? messages.definition.limitHint"
        :error="definitionErrors.max"
        @update:model-value="emit('change', { max: $event })"
      />
    </template>
  </div>
</template>
