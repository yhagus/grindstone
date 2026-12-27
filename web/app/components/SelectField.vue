<script setup lang="ts" generic="Value extends string">
/** A labelled drop-down list. `options` holds the text of each value, in the order shown. */
defineProps<{ name: string; options: Record<Value, string> }>();
const model = defineModel<Value>({ required: true });

const id = useId();
</script>

<template>
  <div class="grid gap-2">
    <Label :for="id">{{ name }}</Label>
    <NativeSelect :id="id" v-model="model" class="w-full">
      <option v-for="[value, text] in Object.entries(options)" :key="value" :value="value">
        {{ text }}
      </option>
    </NativeSelect>
  </div>
</template>
