<script setup lang="ts">
import { CircleAlert, CircleCheck } from "@lucide/vue";

defineProps<{ success?: string; error?: string }>();
</script>

<template>
  <p role="status" class="flex items-center gap-1 text-sm text-success empty:sr-only">
    <template v-if="success">
      <CircleCheck class="size-4 shrink-0" aria-hidden="true" />{{ success }}
    </template>
  </p>
  <p v-if="error" role="alert" class="flex items-center gap-1 text-sm text-destructive">
    <CircleAlert class="size-4 shrink-0" aria-hidden="true" />{{ error }}
  </p>
</template>
