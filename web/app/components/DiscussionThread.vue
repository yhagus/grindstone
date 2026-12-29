<script setup lang="ts">
import { Reply } from "@lucide/vue";

import { commentMessages } from "~/messages/comments";

/** A comment with its replies, of which only a part is loaded, and the form for another one. */
const props = defineProps<{ thread: CommentThread }>();

const messages = useMessages(commentMessages);
const { discussion, drafts, perform } = useDiscussionContext();
const { canComment } = discussion;
const replyButton = useTemplateRef("replyButton");
const frame = useTemplateRef("frame");

const place = computed((): DraftPlace => `reply:${props.thread.comment.id}`);
const isReplying = computed(
  () =>
    drafts.find(place.value) !== undefined && (canComment.value || drafts.isEdited(place.value)),
);
const blocked = computed(() => {
  if (isThreadGone(props.thread)) return messages.value.write.goneThread;
  return canComment.value ? undefined : messages.value.write.forbidden;
});

const isLoading = ref(false);
const { describeApiError } = useApiErrorMessages();
const failure = shallowRef<unknown>();

async function loadReplies(direction: ReplyDirection): Promise<void> {
  if (isLoading.value) return;
  isLoading.value = true;
  failure.value = undefined;
  try {
    await perform(async () => {
      await discussion.loadReplies(props.thread, direction);
      return undefined;
    }, frame.value);
  } catch (error) {
    failure.value = error;
  } finally {
    isLoading.value = false;
  }
}

async function send(body: string): Promise<CommentOutcome> {
  await discussion.reply(props.thread, body);
  return "replied";
}

async function handleClosed(): Promise<void> {
  await nextTick();
  replyButton.value?.querySelector("button")?.focus({ preventScroll: true });
}
</script>

<template>
  <div ref="frame" tabindex="-1" class="space-y-3 outline-none">
    <DiscussionPassage v-if="thread.passage" :passage="thread.passage" />
    <DiscussionComment :comment="thread.comment" :thread="thread">
      <span v-if="canComment && !isReplying" ref="replyButton" class="inline-flex">
        <Button
          type="button"
          variant="ghost"
          size="sm"
          class="touch-target"
          @click="drafts.open(place)"
        >
          <Reply aria-hidden="true" />
          {{ messages.write.reply }}
        </Button>
      </span>
      <span v-if="thread.replyCount > 0" class="px-1 text-xs text-muted-foreground">
        {{ messages.replies.count(thread.replyCount) }}
      </span>
    </DiscussionComment>
    <div
      v-if="thread.replies.items.length > 0 || isReplying"
      class="space-y-4 border-l pl-3 sm:ml-3"
    >
      <Button
        v-if="thread.replies.previousCursor"
        type="button"
        variant="outline"
        size="sm"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isLoading"
        @click="loadReplies('earlier')"
      >
        {{ messages.replies.earlier }}
      </Button>
      <ul v-if="thread.replies.items.length > 0" class="space-y-4">
        <li v-for="reply in thread.replies.items" :key="reply.id">
          <DiscussionComment :comment="reply" :thread="thread" />
        </li>
      </ul>
      <Button
        v-if="thread.replies.nextCursor"
        type="button"
        variant="outline"
        size="sm"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isLoading"
        @click="loadReplies('later')"
      >
        {{ messages.replies.later }}
      </Button>
      <p v-if="failure" role="alert" class="text-sm text-destructive">
        {{ describeApiError(failure) }}
      </p>
      <CommentForm
        v-if="isReplying"
        :place="place"
        :label="messages.write.reply"
        :submit="messages.write.send"
        :blocked="blocked"
        :send="send"
        @closed="handleClosed"
      />
    </div>
  </div>
</template>
