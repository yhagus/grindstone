<script setup lang="ts">
import { CircleCheck, Paperclip } from "@lucide/vue";

import { intakeMessages } from "~/messages/intake";

/** Whether an intake request waits for its files or for a review. */
const props = defineProps<{ isSubmitted: boolean }>();

const messages = useMessages(intakeMessages);
const look = computed(() =>
  props.isSubmitted
    ? { icon: CircleCheck, colors: STATE_COLORS.neutral, text: messages.value.states.submitted }
    : { icon: Paperclip, colors: STATE_COLORS.problem, text: messages.value.states.waiting },
);
</script>

<template>
  <StateMark v-bind="look" />
</template>
