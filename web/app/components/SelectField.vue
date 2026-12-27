<script setup lang="ts" generic="Value extends string">
/**
 * A labelled drop-down list. `options` holds the text of each value on offer, in the order shown. `error`
 * replaces `hint`.
 */
const props = defineProps<{
  name: string;
  options: Partial<Record<Value, string>>;
  hint?: string;
  error?: string;
}>();
const model = defineModel<Value>({ required: true });

const id = useId();
const noteId = `${id}-note`;
const note = computed(() => props.error ?? props.hint);
</script>

<template>
  <div class="grid gap-2">
    <Label :for="id">{{ name }}</Label>
    <NativeSelect
      :id="id"
      v-model="model"
      class="w-full"
      :aria-invalid="error ? true : undefined"
      :aria-describedby="note ? noteId : undefined"
    >
      <option v-for="[value, text] in Object.entries(options)" :key="value" :value="value">
        {{ text }}
      </option>
    </NativeSelect>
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
