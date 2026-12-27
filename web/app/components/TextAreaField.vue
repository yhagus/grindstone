<script setup lang="ts">
/** `<TextField>` for a text of several lines. Hide the label where a heading above says the same. */
const props = defineProps<{
  label: string;
  name: string;
  hint?: string;
  error?: string;
  isLabelHidden?: boolean;
}>();
const model = defineModel<string>({ required: true });

const id = useId();
const noteId = `${id}-note`;
const note = computed(() => props.error ?? props.hint);
</script>

<template>
  <div class="space-y-2">
    <Label :for="id" :class="{ 'sr-only': isLabelHidden }">{{ label }}</Label>
    <Textarea
      :id="id"
      :model-value="model"
      :name="name"
      :aria-invalid="Boolean(error)"
      :aria-describedby="note ? noteId : undefined"
      @update:model-value="model = String($event)"
    />
    <p
      v-if="note"
      :id="noteId"
      class="text-sm"
      :class="error ? 'text-destructive' : 'text-muted-foreground'"
    >
      {{ note }}
    </p>
  </div>
</template>
