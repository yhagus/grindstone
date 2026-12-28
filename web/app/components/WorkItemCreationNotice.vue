<script setup lang="ts">
import { X } from "@lucide/vue";

import { commonMessages } from "~/messages/common";
import { workItemCreationMessages } from "~/messages/workItemCreation";
import { workItemMessages } from "~/messages/workItems";

/** Says over the page what became of the last form for a new work item, and leads there. */
const props = defineProps<{ outcome: CreationOutcome | undefined; workspaceSlug: string }>();
const emit = defineEmits<{ dismiss: [] }>();

const common = useMessages(commonMessages);
const messages = useMessages(workItemCreationMessages);
const itemTexts = useMessages(workItemMessages);
const toItemLink = useWorkItemLink(props.workspaceSlug);

const notice = computed(() => {
  if (!props.outcome) return undefined;
  if (props.outcome.kind === "saved") {
    return {
      text: messages.value.draft.saved,
      link: { label: messages.value.drafts.show, to: toDraftsPath(props.workspaceSlug) },
    };
  }
  const { key } = props.outcome;
  if (key === undefined) return { text: messages.value.createdHidden };
  const { created, open } = itemTexts.value.create;
  return { text: created(key), link: { label: open(key), to: toItemLink(key) } };
});
</script>

<template>
  <!-- An open work item can cover the page. -->
  <Teleport v-if="notice" to="#notices">
    <div role="status">
      <div
        class="flex items-center gap-3 rounded-2xl bg-success-subtle p-3 text-sm text-success shadow-menu"
      >
        <p class="min-w-0 flex-1 wrap-anywhere">
          {{ notice.text }}
          <NuxtLink
            v-if="notice.link"
            :to="notice.link.to"
            class="inline-flex touch-target items-center rounded-sm font-medium underline underline-offset-4"
            @click="emit('dismiss')"
          >
            {{ notice.link.label }}
          </NuxtLink>
        </p>
        <Button
          variant="ghost"
          size="icon-sm"
          class="touch-target"
          :aria-label="common.close"
          @click="emit('dismiss')"
        >
          <X aria-hidden="true" />
        </Button>
      </div>
    </div>
  </Teleport>
</template>
