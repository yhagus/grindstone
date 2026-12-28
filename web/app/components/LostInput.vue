<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

/**
 * Shows input that can no longer be saved, because the user lost the right to. It stays until they discard
 * it, so that nobody loses what they entered without a word. `detail` says why it is not saved.
 */
defineProps<{ detail: string; input: string; discardLabel: string }>();
const emit = defineEmits<{ discard: [] }>();
</script>

<template>
  <Alert variant="destructive">
    <CircleAlert aria-hidden="true" />
    <AlertDescription>
      <p>{{ detail }}</p>
      <p class="wrap-anywhere whitespace-pre-line text-foreground">{{ input }}</p>
      <Button
        type="button"
        variant="outline"
        size="sm"
        class="mt-2 touch-target text-foreground"
        @click="emit('discard')"
      >
        {{ discardLabel }}
      </Button>
    </AlertDescription>
  </Alert>
</template>
