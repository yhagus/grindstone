<script setup lang="ts">
import { workItemMessages } from "~/messages/workItems";

/** The history of a work item, as far as the user may view it, the newest entry first. */
const props = defineProps<{ workspaceId: string; item: WorkItem }>();

const messages = useMessages(workItemMessages);
const { entries: customFields } = useCustomFields(props.workspaceId);
const { entries, failure, isLoading, hasEarlier, loadEarlier, reload } = useWorkItemHistory(
  props.workspaceId,
  () => props.item,
);
const mentions = computed(() => toRichTextNames(props.item.descriptionMentions));
const attachments = computed(() => toRichTextNames(props.item.descriptionAttachments));
</script>

<template>
  <WorkItemSection :workspace-id="workspaceId" name="history" :title="messages.history.title">
    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <p v-if="!entries && !failure" role="status" class="text-sm text-muted-foreground">
      {{ messages.history.loading }}
    </p>
    <p v-else-if="entries?.length === 0" class="text-sm text-muted-foreground">
      {{ messages.history.none }}
    </p>
    <ol v-else-if="entries" class="divide-y border-y">
      <li v-for="entry in entries" :key="entry.id" class="py-3">
        <WorkItemActivityEntry
          :entry="entry"
          :workspace-id="workspaceId"
          :custom-fields="customFields ?? []"
          :mentions="mentions"
          :attachments="attachments"
        />
      </li>
    </ol>
    <Button
      v-if="hasEarlier"
      type="button"
      variant="outline"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isLoading"
      @click="loadEarlier"
    >
      {{ messages.history.earlier }}
    </Button>
  </WorkItemSection>
</template>
