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
    <div class="flex flex-wrap items-center gap-3">
      <Button
        type="submit"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting || !isEdited"
      >
        {{ isSubmitting ? messages.order.saving : messages.order.save }}
      </Button>
      <Button
        v-if="isEdited"
        type="button"
        variant="outline"
        class="touch-target"
        @click="emit('discard')"
      >
        {{ messages.order.discard }}
      </Button>
      <p v-if="isEdited" class="text-sm">{{ messages.order.unsaved }}</p>
      <p v-else-if="isSaved" role="status" class="text-sm">{{ messages.order.saved }}</p>
    </div>
  </form>
</template>
