<script setup lang="ts">
import { inboxMessages } from "~/messages/inbox";

/** Lets the user get the updates of the open work item in their inbox, or no longer. */
const props = defineProps<{ workspaceId: string; openItem: OpenWorkItem; item: WorkItem }>();

const { $api } = useNuxtApp();
const messages = useMessages(inboxMessages);
const params = computed(() => ({
  path: { workspaceId: props.workspaceId, itemId: props.item.id },
}));

/** `undefined` until the API says it. */
const isFollowing = ref<boolean>();
/** Counts the user's own changes, so that no answer from before takes one back. */
let changes = 0;
watch(
  () => props.item,
  (item) => {
    isFollowing.value = item.isFollowing ?? isFollowing.value;
  },
  { immediate: true },
);

// Whoever writes a comment or is mentioned in one follows the work item from then on.
useLiveComments(
  props.workspaceId,
  () => props.item,
  async (noteRequests) => {
    if (isFollowing.value) return true;
    const changesBefore = changes;
    noteRequests(1);
    try {
      const item = await unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/work-items/{itemId}", {
          params: params.value,
        }),
      );
      if (changes === changesBefore) isFollowing.value = item.isFollowing ?? isFollowing.value;
      return true;
    } catch (failure) {
      // The page itself finds out that the work item is gone.
      return isVerdict(failure);
    }
  },
  () => (isFollowing.value ? 0 : 1),
);

async function follow(isWanted: boolean): Promise<void> {
  const address = "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/subscription";
  const options = { params: params.value };
  // The work item says it too, so an answer about that from before must not count either.
  await props.openItem.changeBeside(async () => {
    const answer = await unwrap(
      isWanted ? $api.PUT(address, options) : $api.DELETE(address, options),
    );
    changes += 1;
    isFollowing.value = answer.isFollowing;
  });
}
</script>

<template>
  <FollowButton
    v-if="isFollowing !== undefined"
    :is-following="isFollowing"
    :started="messages.following.started"
    :stopped="messages.following.stopped"
    :follow="follow"
  />
</template>
