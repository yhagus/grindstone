<script setup lang="ts">
/**
 * A named group of checkboxes for several of `options`, which holds the text of each value in the order
 * shown. `error` replaces `hint`. The slot puts something before the text of an option.
 */
const props = defineProps<{
  name: string;
  options: Record<string, string>;
  hint?: string;
  error?: string;
}>();
defineSlots<{ default?(props: { value: string }): unknown }>();
const model = defineModel<readonly string[]>({ required: true });

const id = useId();
const noteId = `${id}-note`;
const note = computed(() => props.error ?? props.hint);

/** Keeps the order of the options, and drops what is no longer one of them. */
function setChecked(value: string, isChecked: boolean): void {
  model.value = Object.keys(props.options).filter((option) =>
    option === value ? isChecked : model.value.includes(option),
  );
}
</script>

<template>
  <fieldset class="min-w-0 space-y-2" :aria-describedby="note ? noteId : undefined">
    <legend class="text-sm font-medium">{{ name }}</legend>
    <div class="max-h-60 overflow-y-auto">
      <div
        v-for="[value, text] in Object.entries(options)"
        :key="value"
        class="flex items-center gap-2 p-1"
      >
        <Checkbox
          :id="`${id}-${value}`"
          :model-value="model.includes(value)"
          :aria-invalid="error ? true : undefined"
          @update:model-value="setChecked(value, $event)"
        />
        <Label :for="`${id}-${value}`" class="touch-target min-w-0 font-normal wrap-anywhere">
          <slot :value="value" />{{ text }}
        </Label>
      </div>
    </div>
    <p
      v-if="note"
      :id="noteId"
      class="text-sm"
      :class="error ? 'text-destructive' : 'text-muted-foreground'"
    >
      {{ note }}
    </p>
  </fieldset>
</template>
