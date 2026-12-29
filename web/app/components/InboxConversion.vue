<script setup lang="ts">
import { SquarePen } from "@lucide/vue";

import { inboxMessages } from "~/messages/inbox";

/** Makes a work item of the comment that the notification is about. The entry stays as it is. */
const props = defineProps<{ notification: InboxNotification }>();

const messages = useMessages(inboxMessages);
const { nameSource } = useInboxTexts();
const { canCreate, openCreation } = useWorkItemCreation();

const source = computed((): ConversionSource | undefined => {
  const { item, page, comment } = props.notification;
  if (!comment) return undefined;
  if (item) return { itemId: item.id, commentId: comment.id };
  return page && { pageId: page.id, commentId: comment.id };
});
</script>

<template>
  <Button
    v-if="source && canCreate"
    type="button"
    variant="ghost"
    size="icon-sm"
    class="touch-target"
    aria-haspopup="dialog"
    :aria-label="messages.actionFor(messages.convert, nameSource(notification))"
    :title="messages.convert"
    @click="openCreation({ source })"
  >
    <SquarePen aria-hidden="true" />
  </Button>
</template>
