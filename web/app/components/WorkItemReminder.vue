<script setup lang="ts">
import { AlarmClock } from "@lucide/vue";

import { reminderMessages } from "~/messages/reminders";

/** Lets the user set a private reminder about the open work item. */
const props = defineProps<{ item: WorkItem }>();

const messages = useMessages(reminderMessages);
const { openReminder } = useReminderForm();

function handleClick(): void {
  openReminder({ source: { kind: "work_item", isAvailable: true, item: props.item } });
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
