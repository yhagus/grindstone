<script setup lang="ts" generic="Value extends string">
import { cn } from "cn";
import { RadioGroupRoot } from "reka-ui";
import type { HTMLAttributes } from "vue";

const props = defineProps<{ class?: HTMLAttributes["class"] }>();
defineSlots<{ default(): unknown }>();

const model = defineModel<Value>({ required: true });
</script>

<template>
  <RadioGroupRoot v-model="model" data-slot="radio-group" :class="cn('grid gap-3', props.class)">
    <slot />
  </RadioGroupRoot>
</template>
