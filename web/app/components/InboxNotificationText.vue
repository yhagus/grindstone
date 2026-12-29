<script setup lang="ts">
import { inboxMessages } from "~/messages/inbox";

/** Who did what and when, with the start of the text that the notification is about. */
const props = defineProps<{ notification: InboxNotification }>();

const messages = useMessages(inboxMessages);
const { describe } = useInboxTexts();
const { formatDateTime } = useDates();
const excerpt = computed(
  () => props.notification.excerpt || props.notification.reminder?.source?.comment?.excerpt,
);
</script>

<template>
  <span class="block wrap-anywhere">{{ describe(notification) }}</span>
  <span v-if="excerpt" class="line-clamp-2 block wrap-anywhere text-muted-foreground">
    {{ excerpt }}
  </span>
  <span class="block text-xs text-muted-foreground">
    <time :datetime="notification.createdAt">{{ formatDateTime(notification.createdAt) }}</time>
    <template v-if="notification.snoozedUntil">
      · {{ messages.snoozedUntil(formatDateTime(notification.snoozedUntil)) }}
    </template>
  </span>
</template>
