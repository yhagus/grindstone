<script setup lang="ts">
import { workspaceMemberMessages } from "~/messages/workspaceMembers";

/**
 * Says that the user no longer owns the workspace, once the API refuses something that only the owner
 * may do. The ownership can change in another tab while a page still offers the controls of the
 * owner. The page loads the workspace again, so that `isOwner` takes these controls away.
 */
const props = defineProps<{ workspaceId: string; isOwner: boolean }>();

const messages = useMessages(workspaceMemberMessages);
const { reload } = useWorkspaceAddress();

const wasRefused = ref(false);
const notice = useTemplateRef("notice");

useOwnershipCheck(props.workspaceId, async () => {
  await reload();
  wasRefused.value = true;
  // The control that had the focus is gone.
  await nextTick();
  notice.value?.focus();
});

// Somebody who gets the ownership back can hand it over again without reading about the refusal.
watch(
  () => props.isOwner,
  (isOwner) => {
    if (isOwner) wasRefused.value = false;
  },
);
</script>

<template>
  <p
    v-if="wasRefused && !isOwner"
    ref="notice"
    role="alert"
    tabindex="-1"
    class="text-sm text-destructive outline-none"
  >
    {{ messages.ownershipLost }}
  </p>
</template>
