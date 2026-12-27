<script setup lang="ts">
import { cn } from "cn";
import { DialogTitle } from "reka-ui";
import type { HTMLAttributes } from "vue";

const props = defineProps<{ class?: HTMLAttributes["class"] }>();
</script>

<template>
  <DialogTitle
    data-slot="dialog-title"
    :class="cn('pr-10 text-lg leading-tight font-semibold', props.class)"
  >
    <slot />
  </DialogTitle>
</template>
