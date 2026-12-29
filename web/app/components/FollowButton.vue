<script setup lang="ts">
import { Bell, BellOff } from "@lucide/vue";

import { inboxMessages } from "~/messages/inbox";

/** Lets the user get the updates of a work item or page in their inbox, or no longer. */
const props = defineProps<{
  isFollowing: boolean;
  /** What to read out after each change. */
  started: string;
  stopped: string;
  follow: (isWanted: boolean) => Promise<void>;
}>();

const messages = useMessages(inboxMessages);
const { describeApiError } = useApiErrorMessages();
const isRunning = ref(false);
const outcome = ref("");
const failure = shallowRef<unknown>();

async function toggle(): Promise<void> {
  if (isRunning.value) return;
  isRunning.value = true;
  failure.value = undefined;
  outcome.value = "";
  const isWanted = !props.isFollowing;
  try {
    await props.follow(isWanted);
    outcome.value = isWanted ? props.started : props.stopped;
  } catch (error) {
    failure.value = error;
  } finally {
    isRunning.value = false;
  }
}
</script>

<template>
  <div class="space-y-3">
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
