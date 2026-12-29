<script setup lang="ts">
import type { components } from "~/generated/api";
import { commentMessages } from "~/messages/comments";

/** The discussion of the open work item, as a section of it. */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  openItem: OpenWorkItem;
  item: WorkItem;
}>();

const { $api } = useNuxtApp();
const messages = useMessages(commentMessages);
const section = useTemplateRef("section");
const linkedId = useLinkedCommentId();
const itemId = props.item.id;

const drafts = useCommentDrafts();
const discussion = useDiscussion({
  workspaceId: props.workspace.id,
  requests: createWorkItemComments($api, props.workspace.id, itemId),
  // Each answer about the work item can bring other rights here.
  readRights: () => props.item,
  isAbout: (message) => message.type === "comments" && message.changed.includes(itemId),
  readLinkedId: () => linkedId.value,
  isNeeded: drafts.isNeeded,
});
const { threads, hasMore } = discussion;
const subject: DiscussionSubject = {
  kind: "work_item",
  place: { itemId },
  attachments: useWorkItemAttachments(props.workspace.id, props.openItem, itemId),
  reloadFiles: () => props.openItem.reload(),
  isReadOnly: () => props.openItem.isReadOnly.value,
  readMentionPlace: () => ({ workspaceId: props.workspace.id, listId: props.item.listId }),
  readReminderSource: () => ({ item: props.item }),
  readListId: () => props.item.listId,
  start: (body) => discussion.start({ body }),
};

async function reveal(): Promise<void> {
  await section.value?.reveal();
}
</script>

<template>
  <WorkItemSection
    ref="section"
    :workspace-id="workspace.id"
    name="discussion"
    :title="messages.title"
  >
    <DiscussionThreads
      :workspace-id="workspace.id"
      :workspace-slug="workspace.slug"
      :subject="subject"
      :discussion="discussion"
      :drafts="drafts"
      :threads="threads"
      :none="messages.none"
      :has-more="hasMore"
      :load-more="discussion.loadMore"
      :reveal="reveal"
    />
  </WorkItemSection>
</template>
