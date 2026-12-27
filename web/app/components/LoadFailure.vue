<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { commonMessages } from "~/messages/common";

/** Explains why something did not load and offers to try again. */
defineProps<{ error: unknown }>();
const emit = defineEmits<{ retry: [] }>();

const messages = useMessages(commonMessages);
const { describeApiError } = useApiErrorMessages();
</script>

<template>
  <div class="space-y-4">
    <Alert variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ describeApiError(error) }}</AlertDescription>
    </Alert>
    <Button type="button" @click="emit('retry')">{{ messages.tryAgain }}</Button>
  </div>
</template>
