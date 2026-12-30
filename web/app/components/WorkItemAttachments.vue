<script setup lang="ts">
import { attachmentMessages } from "~/messages/attachments";

/** The files of the open work item, and those that the user is sending to it. */
const props = defineProps<{ workspaceId: string; openItem: OpenWorkItem; item: WorkItem }>();

const messages = useMessages(attachmentMessages);
const attachments = useWorkItemAttachments(props.workspaceId, props.openItem, props.item.id);
// What the user may view can change without another revision, so each answer of the API counts.
watch(
  () => props.item,
  () => void attachments.reload(),
);
</script>

<template>
  <WorkItemSection :workspace-id="workspaceId" name="attachments" :title="messages.title">
    <AttachmentPanel :attachments="attachments" :reload-owner="() => openItem.reload()" />
  </WorkItemSection>
</template>
