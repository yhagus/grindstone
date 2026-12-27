<script setup lang="ts" generic="Value extends string">
/**
 * A named group of radio buttons. `options` holds the text of each value, in the order shown. The slot
 * puts something before the text of an option.
 */
defineProps<{ name: string; options: Record<Value, string>; hint?: string }>();
defineSlots<{ default?(props: { value: string }): unknown }>();
const model = defineModel<Value>({ required: true });

const id = useId();
</script>

<template>
  <div class="space-y-3">
    <p :id="id" class="text-sm font-medium">{{ name }}</p>
    <p v-if="hint" :id="`${id}-hint`" class="text-sm text-muted-foreground">{{ hint }}</p>
    <RadioGroup
      v-model="model"
      :aria-labelledby="id"
      :aria-describedby="hint && `${id}-hint`"
      class="flex flex-wrap gap-x-6 gap-y-3 max-md:gap-y-0 pointer-coarse:gap-y-0"
    >
      <div
        v-for="[value, text] in Object.entries(options)"
        :key="value"
        class="flex items-center gap-2"
      >
        <RadioGroupItem :id="`${id}-${value}`" :value="value" />
        <Label :for="`${id}-${value}`" class="touch-target font-normal"
          ><slot :value="value" />{{ text }}</Label
        >
      </div>
    </RadioGroup>
  </div>
</template>
