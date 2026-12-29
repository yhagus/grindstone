<script setup lang="ts">
import { inboxMessages } from "~/messages/inbox";
import type { LiveMessage } from "~/utils/liveConnection";

/** Lets the user get the news of the discussion of the open page in their inbox, or no longer. */
const props = defineProps<{ workspaceId: string; pageId: string }>();

const { $api } = useNuxtApp();
const messages = useMessages(inboxMessages);
const address = "/api/v1/workspaces/{workspaceId}/pages/{pageId}/subscription";
const params = { path: { workspaceId: props.workspaceId, pageId: props.pageId } };

/** `undefined` until the API says it. */
const isFollowing = ref<boolean>();
/** Counts the user's own changes, so that no answer from before takes one back. */
let changes = 0;

const reading = createLiveReading(
  async (noteRequests) => {
    const changesBefore = changes;
    noteRequests(1);
    try {
      const answer = await unwrap($api.GET(address, { params }));
      if (changes === changesBefore) isFollowing.value = answer.isFollowing;
      return true;
    } catch (failure) {
      // The page itself finds out that it is gone.
      return isVerdict(failure);
    }
  },
  () => 1,
);
reading.requestNow();
useLiveUpdates(props.workspaceId, (message) => {
  if (canChangeFollowing(message)) reading.request();
});

/** Whoever writes a comment, is assigned to one or is mentioned follows the page from then on. */
function canChangeFollowing(message: LiveMessage): boolean {
  if (message.type === "refresh" || message.type === "subscribed") return true;
  return (
    message.type === "page_comments" && !isFollowing.value && message.changed.includes(props.pageId)
  );
}

async function follow(isWanted: boolean): Promise<void> {
  const answer = await unwrap(
    isWanted ? $api.PUT(address, { params }) : $api.DELETE(address, { params }),
  );
  changes += 1;
  isFollowing.value = answer.isFollowing;
}
</script>

<template>
  <FollowButton
    v-if="isFollowing !== undefined"
    :is-following="isFollowing"
    :started="messages.following.startedPage"
    :stopped="messages.following.stoppedPage"
    :follow="follow"
  />
</template>
