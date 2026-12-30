<script setup lang="ts">
import { Paperclip } from "@lucide/vue";

import { intakeMessages } from "~/messages/intake";

/** The status of an intake request, or that it still waits for its files. */
defineProps<{ request: Pick<IntakeRequest, "submittedAt" | "status"> }>();

const messages = useMessages(intakeMessages);
</script>

<template>
  <TriageStatusMark v-if="request.submittedAt" :status="request.status" />
  <StateMark
    v-else
    :icon="Paperclip"
    :colors="STATE_COLORS.problem"
    :text="messages.states.waiting"
  />
</template>
