<script setup lang="ts">
import { notificationSettingsMessages } from "~/messages/notificationSettings";

/** A group of events with its name, and in the slot how the user hears of it. */
defineProps<{ event: NotificationEventGroup }>();
defineSlots<{ default(): unknown }>();

const messages = useMessages(notificationSettingsMessages);
const nameId = useId();
const detailId = useId();
</script>

<template>
  <div
    role="group"
    :aria-labelledby="nameId"
    :aria-describedby="detailId"
    class="grid gap-x-6 gap-y-2 border-b py-3 md:grid-cols-[16rem_1fr] md:items-center"
  >
    <div class="text-sm">
      <p :id="nameId" class="font-medium">{{ messages.events[event].name }}</p>
      <p :id="detailId" class="text-muted-foreground">{{ messages.events[event].detail }}</p>
    </div>
    <slot />
  </div>
</template>
