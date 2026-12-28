<script setup lang="ts">
import { Bell, BellOff } from "@lucide/vue";

import { inboxMessages } from "~/messages/inbox";

/** Lets the user get the updates of the open work item in their inbox, or no longer. */
const props = defineProps<{ workspaceId: string; openItem: OpenWorkItem; item: WorkItem }>();

const { $api } = useNuxtApp();
const messages = useMessages(inboxMessages);
const { describeApiError } = useApiErrorMessages();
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

const isRunning = ref(false);
const outcome = ref("");
const failure = shallowRef<unknown>();

async function toggle(): Promise<void> {
  if (isRunning.value) return;
  isRunning.value = true;
  failure.value = undefined;
  outcome.value = "";
  const address = "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/subscription";
  const options = { params: params.value };
  try {
    // The work item says it too, so an answer about that from before must not count either.
    await props.openItem.changeBeside(async () => {
      const answer = await unwrap(
        isFollowing.value ? $api.DELETE(address, options) : $api.PUT(address, options),
      );
      changes += 1;
      isFollowing.value = answer.isFollowing;
    });
    const { started, stopped } = messages.value.following;
    outcome.value = isFollowing.value ? started : stopped;
  } catch (error) {
    failure.value = error;
  } finally {
    isRunning.value = false;
  }
}
</script>

<template>
  <div v-if="isFollowing !== undefined" class="space-y-3">
    <Button
      type="button"
      variant="outline"
      size="sm"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isRunning"
      @click="toggle"
    >
      <BellOff v-if="isFollowing" aria-hidden="true" />
      <Bell v-else aria-hidden="true" />
      {{ isFollowing ? messages.following.unfollow : messages.following.follow }}
    </Button>
    <p role="status" class="sr-only">{{ outcome }}</p>
    <p v-if="failure" role="alert" class="text-sm text-destructive">
      {{ describeApiError(failure) }}
    </p>
  </div>
</template>
