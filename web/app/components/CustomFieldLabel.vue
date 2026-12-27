<script setup lang="ts">
import { customFieldMessages } from "~/messages/customFields";

/** A custom field with everything that its definition says. */
const props = defineProps<{ field: CustomField }>();

const messages = useMessages(customFieldMessages);
const { describeLimits } = useCustomFieldTexts();
const limits = computed(() => describeLimits(props.field));
</script>

<template>
  <span class="block space-y-1">
    <span class="block font-medium wrap-anywhere">{{ field.name }}</span>
    <span class="block text-sm font-normal wrap-anywhere text-muted-foreground">
      {{ messages.types[field.type] }}<template v-if="limits"> ({{ limits }})</template> ·
      {{ messages.keyOf(field.key) }}
    </span>
    <span
      v-if="field.description"
      class="block text-sm font-normal wrap-anywhere whitespace-pre-line text-muted-foreground"
      >{{ field.description }}</span
    >
    <span
      v-if="field.config.options.length > 0"
      class="flex flex-wrap gap-x-4 gap-y-1 text-sm font-normal"
    >
      <span
        v-for="option in field.config.options"
        :key="option.id"
        class="inline-flex items-center gap-2 wrap-anywhere"
      >
        <ColorMark :color="option.color" />{{ option.name }}
      </span>
    </span>
  </span>
</template>
