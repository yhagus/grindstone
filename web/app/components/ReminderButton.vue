<script setup lang="ts">
import { AlarmClock } from "@lucide/vue";

import { reminderMessages } from "~/messages/reminders";

/** Lets the user set a private reminder about the open work item or page. */
const props = defineProps<{ source: ReminderSource }>();

const messages = useMessages(reminderMessages);
const { openReminder } = useReminderForm();

function handleClick(): void {
  openReminder({ source: props.source });
}
</script>

<template>
  <Button
    type="button"
    variant="outline"
    size="sm"
    class="touch-target"
    aria-haspopup="dialog"
    @click="handleClick"
  >
    <AlarmClock aria-hidden="true" />
    {{ messages.remindMe }}
  </Button>
</template>
