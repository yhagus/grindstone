<script setup lang="ts">
import { commentMessages } from "~/messages/comments";

/**
 * The thread of the comment that the address names. Without that, the thread moves to its place among the others,
 * where it starts afresh. What is typed stays then, but not a file that is on its way, so this asks first.
 */
defineProps<{ thread: CommentThread }>();
const emit = defineEmits<{ close: [] }>();

const messages = useMessages(commentMessages);
const leaving = useTemplateRef("leaving");
const isUploading = collectUnsavedEdits();
reportUnsavedEdits(isUploading);

onBeforeRouteUpdate((to, from) => {
  // Whoever shows the work item asks before another one takes its place.
  const isSameItem = isSamePlace(to, from) && to.query.item === from.query.item;
  if (!isUploading.value || !isSameItem || to.query.comment === from.query.comment) return true;
  return leaving.value?.ask();
});
</script>

<template>
  <div class="space-y-3 border-y py-4">
    <DiscussionThread :key="thread.comment.id" :thread="thread" />
    <Button type="button" variant="outline" size="sm" class="touch-target" @click="emit('close')">
      {{ messages.link.close }}
    </Button>
    <!-- It asks only for the guard above. The page has one of its own for everything else. -->
    <LeaveConfirmation
      ref="leaving"
      :is-edited="false"
      :detail="messages.link.uploading"
      :submit="messages.link.leave"
    />
  </div>
</template>
