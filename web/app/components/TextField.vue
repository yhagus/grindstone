<script setup lang="ts">
// Other attributes, such as type, name and autocomplete, go to the input.
defineOptions({ inheritAttrs: false });

/**
 * `hint` helps before the first attempt. `error` replaces it. `problemId` is the ID of a text elsewhere that
 * says what is wrong, for a field that shares it with others.
 */
const props = defineProps<{
  label: string;
  hint?: string;
  error?: string;
  problemId?: string;
}>();
const model = defineModel<string>({ required: true });

const id = useId();
const errorId = `${id}-error`;
const hintId = `${id}-hint`;
const descriptionId = computed(() => {
  if (props.error) return errorId;
  return [props.problemId, props.hint && hintId].filter(Boolean).join(" ") || undefined;
});
</script>

<template>
  <div class="space-y-2">
    <Label :for="id">{{ label }}</Label>
    <Input
      v-bind="$attrs"
      :id="id"
      :model-value="model"
      :aria-invalid="Boolean(error || problemId)"
      :aria-describedby="descriptionId"
      @update:model-value="model = String($event)"
    />
    <p v-if="error" :id="errorId" class="text-sm text-destructive">{{ error }}</p>
    <p v-else-if="hint" :id="hintId" class="text-sm text-muted-foreground">{{ hint }}</p>
  </div>
</template>
