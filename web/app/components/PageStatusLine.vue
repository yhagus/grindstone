<script setup lang="ts">
import { CircleCheck, CloudOff, Eye, LoaderCircle, RefreshCw, TriangleAlert } from "@lucide/vue";
import type { Component } from "vue";

import { pageTextMessages } from "~/messages/pageText";
import { isKeptFromLoading, needsAction } from "~/utils/pageStatus";
import type { PageStatus } from "~/utils/pageStatus";

/** Whether the edits are saved, in words and a picture. It is read out only when something goes wrong or ends. */
const props = defineProps<{ status: PageStatus }>();

const ICONS: Record<PageStatus, Component> = {
  opening: LoaderCircle,
  offline: CloudOff,
  unreachable: CloudOff,
  tooMany: CloudOff,
  saved: CircleCheck,
  saving: LoaderCircle,
  viewing: Eye,
  reconnecting: RefreshCw,
  unsavedOffline: CloudOff,
  misunderstood: TriangleAlert,
  READ_ONLY: TriangleAlert,
  INVALID_CONTENT: TriangleAlert,
  PAGE_TOO_LARGE: TriangleAlert,
  EDIT_TOO_LARGE: TriangleAlert,
};

const messages = useMessages(pageTextMessages);
const isTurning = computed(() => props.status === "saving" || props.status === "opening");

/** What to read out. Every pause while somebody writes ends in "Saved", which nobody wants to hear each time. */
const spoken = ref<PageStatus | "editable">();
let hadTrouble = false;
watch(
  () => props.status,
  (status, former) => {
    if (status === "saving" || status === "opening") return;
    if (status === "saved") {
      const settled = hadTrouble ? status : undefined;
      spoken.value = former === "viewing" ? "editable" : settled;
      hadTrouble = false;
      return;
    }
    spoken.value = status;
    hadTrouble = status !== "viewing";
  },
);
const announcement = useSettledText(() => {
  if (spoken.value === "editable") return messages.value.editable;
  return spoken.value && messages.value.statuses[spoken.value];
});
</script>

<template>
  <div>
    <p
      class="flex items-center gap-1.5 text-sm"
      :class="{
        'text-destructive': needsAction(status),
        'text-warning':
          status === 'unsavedOffline' || status === 'reconnecting' || isKeptFromLoading(status),
        'text-muted-foreground': isTurning || status === 'saved' || status === 'viewing',
      }"
    >
      <component
        :is="ICONS[status]"
        aria-hidden="true"
        class="size-4 shrink-0"
        :class="{ 'animate-spin motion-reduce:animate-none': isTurning }"
      />
      {{ messages.statuses[status] }}
    </p>
    <p role="status" class="sr-only">{{ announcement }}</p>
  </div>
</template>
