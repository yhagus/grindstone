<script setup lang="ts" generic="Value extends string">
/** A named group of radio buttons. `options` holds the text of each value, in the order shown. */
defineProps<{ name: string; options: Record<Value, string> }>();
const model = defineModel<Value>({ required: true });

const id = useId();
</script>

<template>
  <div class="space-y-3">
    <p :id="id" class="text-sm font-medium">{{ name }}</p>
    <RadioGroup v-model="model" :aria-labelledby="id" class="flex flex-wrap gap-x-6 gap-y-3">
      <div
        v-for="[value, text] in Object.entries(options)"
        :key="value"
        class="flex items-center gap-2"
      >
        <RadioGroupItem :id="`${id}-${value}`" :value="value" />
        <Label :for="`${id}-${value}`" class="font-normal">{{ text }}</Label>
      </div>
    </RadioGroup>
  </div>
</template>
