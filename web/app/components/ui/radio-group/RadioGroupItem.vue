<script setup lang="ts">
import { cn } from "cn";
import { RadioGroupIndicator, RadioGroupItem } from "reka-ui";
import type { HTMLAttributes } from "vue";

const props = defineProps<{ value: string; class?: HTMLAttributes["class"] }>();
</script>

<template>
  <RadioGroupItem
    data-slot="radio-group-item"
    :value="value"
    :class="
      cn(
        'grid size-4 shrink-0 place-items-center rounded-full border border-input bg-background text-primary data-[state=checked]:border-primary',
        props.class,
      )
    "
  >
    <RadioGroupIndicator class="size-2 rounded-full bg-current" />
  </RadioGroupItem>
</template>
