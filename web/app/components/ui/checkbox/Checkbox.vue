<script setup lang="ts">
import { Check } from "@lucide/vue";
import { cn } from "cn";
import { CheckboxIndicator, CheckboxRoot } from "reka-ui";
import type { HTMLAttributes } from "vue";

const props = defineProps<{ disabled?: boolean; class?: HTMLAttributes["class"] }>();
const model = defineModel<boolean>({ required: true });
</script>

<template>
  <CheckboxRoot
    data-slot="checkbox"
    :model-value="model"
    :disabled="disabled"
    :class="
      cn(
        'grid size-4 shrink-0 place-items-center rounded-sm border border-input bg-background text-primary-foreground disabled:cursor-not-allowed disabled:opacity-50 data-[state=checked]:border-primary data-[state=checked]:bg-primary',
        props.class,
      )
    "
    @update:model-value="model = $event === true"
  >
    <CheckboxIndicator>
      <Check aria-hidden="true" class="size-3.5" />
    </CheckboxIndicator>
  </CheckboxRoot>
</template>
