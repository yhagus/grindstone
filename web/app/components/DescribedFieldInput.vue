<script setup lang="ts">
/** `<CustomFieldInput>` with what the workspace says about the field below it, as in a form. */
defineProps<{
  field: CustomField;
  isRequired: boolean;
  listId?: string;
  error?: string;
}>();
const model = defineModel<CustomFieldValue>({ required: true });
</script>

<template>
  <div class="space-y-1">
    <CustomFieldInput
      v-model="model"
      :field="field"
      :is-required="isRequired"
      :list-id="listId"
      :error="error"
    />
    <p
      v-if="field.description"
      class="text-sm wrap-anywhere whitespace-pre-line text-muted-foreground"
    >
      {{ field.description }}
    </p>
  </div>
</template>
