<script setup lang="ts">
import { publicationMessages } from "~/messages/publications";

/** Reminds everybody who works on something published that others can read it. Absent while it is not published. */
const props = defineProps<{ state: PublicationState | undefined }>();
const emit = defineEmits<{ open: [] }>();

const messages = useMessages(publicationMessages);
const status = computed(() => props.state && readPublicationStatus(props.state));
</script>

<template>
  <button
    v-if="status && status !== 'unpublished'"
    type="button"
    aria-haspopup="dialog"
    :aria-label="messages.badge(messages.statuses[status])"
    class="inline-flex touch-target items-center justify-center rounded-2xl"
    @click="emit('open')"
  >
    <PublicationMark :status="status" />
  </button>
</template>
