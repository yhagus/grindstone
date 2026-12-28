<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

/** Says why the API refused something about a cycle, with the work items that stand in the way. */
defineProps<{ error: unknown }>();

const { describeCycleRefusal } = useCycleRefusals();
</script>

<template>
  <Alert variant="destructive">
    <CircleAlert aria-hidden="true" />
    <AlertDescription>
      <p>{{ describeCycleRefusal(error) }}</p>
      <ConflictingWorkItems :error="error" />
    </AlertDescription>
  </Alert>
</template>
