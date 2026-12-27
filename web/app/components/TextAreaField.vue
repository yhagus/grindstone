<script setup lang="ts">
/** `<TextField>` for a text of several lines. */
const props = defineProps<{ label: string; name: string; hint?: string; error?: string }>();
const model = defineModel<string>({ required: true });

const id = useId();
const noteId = `${id}-note`;
const note = computed(() => props.error ?? props.hint);
</script>

<template>
  <div class="space-y-2">
    <Label :for="id">{{ label }}</Label>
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
