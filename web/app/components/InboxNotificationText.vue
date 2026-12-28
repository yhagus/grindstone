<script setup lang="ts">
import { inboxMessages } from "~/messages/inbox";

/** Who did what and when, with the start of the text that the notification is about. */
defineProps<{ notification: InboxNotification }>();

const messages = useMessages(inboxMessages);
const { describe } = useInboxTexts();
const { formatDateTime } = useDates();
</script>

<template>
  <span class="block wrap-anywhere">{{ describe(notification) }}</span>
  <!-- A reminder that stands alone has its text as the title of the entry. -->
  <span
    v-if="notification.excerpt && notification.item"
    class="line-clamp-2 block wrap-anywhere text-muted-foreground"
  >
    {{ notification.excerpt }}
  </span>
  <span class="block text-xs text-muted-foreground">
    <time :datetime="notification.createdAt">{{ formatDateTime(notification.createdAt) }}</time>
    <template v-if="notification.snoozedUntil">
      · {{ messages.snoozedUntil(formatDateTime(notification.snoozedUntil)) }}
    </template>
  </span>
</template>
