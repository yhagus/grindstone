<script setup lang="ts">
import { fieldSettingsMessages } from "~/messages/fieldSettings";

/** The custom fields of a new work item as people fill them in. What somebody enters here goes nowhere. */
const props = defineProps<{ fields: readonly FormField[]; isUnsaved: boolean; listId?: string }>();

const messages = useMessages(fieldSettingsMessages);
const titleId = useId();

/** What the user tries out, by the ID of the field. */
const entered = shallowRef<Record<string, CustomFieldValue>>({});
watch(
  () => JSON.stringify(props.fields),
  () => {
    // The form starts with its defaults again.
    entered.value = {};
  },
);

function readValue({ field, defaultValue }: FormField): CustomFieldValue {
  // An entered `null` is a default that the user took out.
  return field.id in entered.value ? (entered.value[field.id] ?? null) : defaultValue;
}

function enter(fieldId: string, value: CustomFieldValue): void {
  entered.value = { ...entered.value, [fieldId]: value };
}
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4">
    <div class="space-y-1">
      <h3 :id="titleId" class="font-semibold">{{ messages.preview.title }}</h3>
      <p class="text-sm text-muted-foreground">{{ messages.preview.detail }}</p>
      <p class="text-sm text-muted-foreground">{{ messages.preview.hidden }}</p>
      <p v-if="isUnsaved" role="status" class="text-sm">{{ messages.preview.unsaved }}</p>
    </div>
    <p v-if="fields.length === 0" class="text-sm text-muted-foreground">
      {{ messages.preview.none }}
    </p>
    <div v-else class="space-y-5 rounded-md border p-4">
      <div v-for="formField in fields" :key="formField.field.id" class="space-y-1">
        <CustomFieldInput
          :model-value="readValue(formField)"
          :field="formField.field"
          :is-required="formField.isRequired"
          :list-id="listId"
          @update:model-value="enter(formField.field.id, $event)"
        />
        <p
          v-if="formField.field.description"
          class="text-sm wrap-anywhere whitespace-pre-line text-muted-foreground"
        >
          {{ formField.field.description }}
        </p>
      </div>
    </div>
  </section>
</template>
