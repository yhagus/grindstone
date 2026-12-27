<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { commonMessages } from "~/messages/common";

/** Saves or discards the order that the user gave the items of an `<ArrangeableList>` above it. */
defineProps<{
  isEdited: boolean;
  /** Whether the order was saved and the user has not changed it since. */
  isSaved: boolean;
  isSubmitting: boolean;
  problem?: string;
}>();
const emit = defineEmits<{ submit: [event: Event]; discard: [] }>();

const messages = useMessages(commonMessages);
</script>

<template>
  <form class="space-y-4" @submit.prevent="emit('submit', $event)">
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <EditControls
      :texts="{ ...messages.order, submit: messages.order.save, submitting: messages.order.saving }"
      :is-edited="isEdited"
      :was-saved="isSaved"
      :is-submitting="isSubmitting"
      @discard="emit('discard')"
    />
  </form>
</template>
