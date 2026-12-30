<script setup lang="ts">
import { publicationMessages } from "~/messages/publications";

/**
 * Reminds everybody who works on something published that others can open it. Absent while it is not published, unless
 * `isAlwaysShown`. In a list, `subject` tells it from the badges of the other rows.
 */
const props = defineProps<{
  state: PublicationState | undefined;
  subject?: string;
  isAlwaysShown?: boolean;
}>();
const emit = defineEmits<{ open: [] }>();

const messages = useMessages(publicationMessages);
const status = computed(() => {
  const current = props.state && readPublicationStatus(props.state);
  return current === "unpublished" && !props.isAlwaysShown ? undefined : current;
});
const label = computed(() => {
  if (!status.value) return undefined;
  const text = messages.value.badge(messages.value.statuses[status.value]);
  return props.subject ? `${props.subject}: ${text}` : text;
});
</script>

<template>
  <button
    v-if="status"
    type="button"
    aria-haspopup="dialog"
    :aria-label="label"
    class="inline-flex touch-target items-center justify-center rounded-2xl"
    @click="emit('open')"
  >
    <PublicationMark :status="status" />
  </button>
</template>
