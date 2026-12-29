<script setup lang="ts">
import { workItemMessages } from "~/messages/workItems";

/** The description of the open work item, which refers to people and to files of that work item. */
const props = defineProps<{ workspaceId: string; openItem: OpenWorkItem; item: WorkItem }>();

const messages = useMessages(workItemMessages);
const edit = useWorkItemEdit(props.openItem, ["description"]);
const { error } = edit;
const { fields: errors, isExplained } = useWorkItemFieldErrors(error);
const itemFiles = useWorkItemAttachments(props.workspaceId, props.openItem, props.item.id);
const { files } = itemFiles;
const { openAttachment, problem: downloadProblem } = useReferencedFiles(itemFiles);

const text = computed({
  get: () => edit.content.value.description ?? "",
  set: (description) => edit.change({ description }),
});
const mentions = computed(() => toRichTextNames(props.item.descriptionMentions));
/** The section of the attachments has a new file before the next answer about the description. */
const attachments = computed(() => [
  ...toRichTextNames(props.item.descriptionAttachments),
  ...(files.value ?? []),
]);
</script>

<template>
  <WorkItemProperty
    :edit="edit"
    :name="messages.fields.description"
    :can-edit="openItem.canEdit('description')"
    :describe="({ description }) => description || messages.none"
    :is-explained="isExplained"
  >
    <RichTextField
      v-model="text"
      :label="messages.fields.description"
      name="description"
      surface="description"
      :most-characters="MOST_DESCRIPTION_CHARACTERS"
      :error="errors.description"
      is-label-hidden
      :mentions="mentions"
      :attachments="attachments"
      :mention-place="{ workspaceId, listId: item.listId }"
      :files="files ?? []"
      :open-attachment="openAttachment"
    />
    <template #reading>
      <LazyRichText
        v-if="item.description"
        :text="item.description"
        surface="description"
        :mentions="mentions"
        :attachments="attachments"
        :open-attachment="openAttachment"
      />
      <p v-else class="text-sm">{{ messages.none }}</p>
    </template>
    <template #value="{ values }">
      <LazyRichText
        v-if="values.description"
        class="text-foreground"
        :text="values.description"
        surface="description"
        :mentions="mentions"
        :attachments="attachments"
      />
      <p v-else>{{ messages.none }}</p>
    </template>
  </WorkItemProperty>
  <p v-if="downloadProblem" role="alert" class="text-sm text-destructive">{{ downloadProblem }}</p>
</template>
