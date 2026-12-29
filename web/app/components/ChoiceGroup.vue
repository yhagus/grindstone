<script setup lang="ts" generic="Value extends string">
/**
 * A named group of radio buttons. `options` holds the text of each value, in the order shown. The slot
 * puts something before the text of an option.
 */
defineProps<{
  name: string;
  options: Partial<Record<Value, string>>;
  hint?: string;
  compact?: boolean;
}>();
defineSlots<{ default?(props: { value: string }): unknown }>();
const model = defineModel<Value>({ required: true });

const id = useId();
</script>

<template>
  <div :class="{ 'space-y-2': !compact }">
    <p :id="id" class="text-sm font-medium" :class="{ 'sr-only': compact }">{{ name }}</p>
    <p v-if="hint" :id="`${id}-hint`" class="text-sm text-muted-foreground">{{ hint }}</p>
    <RadioGroup
      v-model="model"
      :aria-labelledby="id"
      :aria-describedby="hint && `${id}-hint`"
      class="flex flex-wrap"
      :class="compact ? 'gap-1' : 'gap-x-4 gap-y-2 max-md:gap-y-0 pointer-coarse:gap-y-0'"
    >
      <div
        v-for="[value, text] in Object.entries(options)"
        :key="value"
        class="relative flex items-center gap-2"
      >
        <RadioGroupItem
          :id="`${id}-${value}`"
          :value="value"
          :class="{ 'peer sr-only': compact }"
        />
        <Label
          :for="`${id}-${value}`"
          class="touch-target"
          :class="
            compact
              ? 'min-h-6 cursor-pointer rounded-2xl border border-transparent px-[6px] text-muted-foreground peer-focus-visible:outline-2 peer-data-[state=checked]:border-theme-border peer-data-[state=checked]:bg-theme-subtle peer-data-[state=checked]:text-theme-text hover:bg-accent peer-data-[state=checked]:hover:bg-theme-subtle-hover'
              : 'font-normal'
          "
          ><slot :value="value" />{{ text }}</Label
        >
      </div>
    </RadioGroup>
  </div>
</template>
