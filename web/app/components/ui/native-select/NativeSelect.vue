<script setup lang="ts" generic="Value extends string">
import { cn } from "cn";
import type { HTMLAttributes } from "vue";

const props = defineProps<{ class?: HTMLAttributes["class"] }>();
defineSlots<{ default(): unknown }>();

const model = defineModel<Value>({ required: true });
</script>

<template>
  <select
    v-model="model"
    data-slot="native-select"
    :class="
      cn(
        'h-9 touch-target min-w-0 rounded-md border border-input bg-background px-2 text-sm shadow-xs disabled:cursor-not-allowed disabled:opacity-50 aria-invalid:border-destructive',
        props.class,
      )
    "
  >
    <slot />
  </select>
</template>
