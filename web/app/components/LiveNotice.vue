<script setup lang="ts">
import { CloudOff, X } from "@lucide/vue";

import { commonMessages } from "~/messages/common";
import { liveUpdateMessages } from "~/messages/liveUpdates";

/**
 * Says that changes of others do not arrive at the moment. It goes by itself once they do again, without
 * another word. It floats over the page. A dialog covers that, so it holds one of its own with `isInline`.
 */
const { isInline = false } = defineProps<{ isInline?: boolean }>();

const { isLost } = useNuxtApp().$live;
const common = useMessages(commonMessages);
const messages = useMessages(liveUpdateMessages);
const isDismissed = ref(false);
/** Where the user was before they went to this notice. */
let lastPlace: HTMLElement | undefined;

function rememberPlace({ relatedTarget, currentTarget }: FocusEvent): void {
  if (!(relatedTarget instanceof HTMLElement) || !(currentTarget instanceof HTMLElement)) return;
  if (!currentTarget.contains(relatedTarget)) lastPlace = relatedTarget;
}

async function dismiss(): Promise<void> {
  isDismissed.value = true;
  await nextTick();
  const place = lastPlace?.isConnected ? lastPlace : document.getElementById("main-content");
  place?.focus();
}

watch(isLost, () => {
  isDismissed.value = false;
});
</script>

<template>
  <!-- It is always there, because screen readers announce only what changes inside. -->
  <div role="status" @focusin="rememberPlace">
    <Alert
      v-if="isLost && !isDismissed"
      :class="isInline ? undefined : 'border-0 pr-14 shadow-menu'"
    >
      <CloudOff aria-hidden="true" />
      <AlertDescription class="text-foreground">{{ messages.lost }}</AlertDescription>
      <Button
        v-if="!isInline"
        variant="ghost"
        size="icon-sm"
        class="absolute top-2 right-2 touch-target"
        :aria-label="common.close"
        @click="dismiss"
      >
        <X aria-hidden="true" />
      </Button>
    </Alert>
  </div>
</template>
