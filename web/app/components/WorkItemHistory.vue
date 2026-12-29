<script setup lang="ts">
import type { components } from "~/generated/api";
import { workItemMessages } from "~/messages/workItems";

/** The history of a work item, as far as the user may view it, the newest entry first. */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  item: WorkItem;
}>();

const messages = useMessages(workItemMessages);
const { entries: customFields } = useCustomFields(props.workspace.id);
const { entries, failure, isLoading, hasEarlier, loadEarlier, reload } = useWorkItemHistory(
  props.workspace.id,
  () => props.item,
);
const { canReadIn } = useAutomationAccess();
const mentions = computed(() => toRichTextNames(props.item.descriptionMentions));
const attachments = computed(() => toRichTextNames(props.item.descriptionAttachments));
</script>

<template>
  <WorkItemSection :workspace-id="workspace.id" name="history" :title="messages.history.title">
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
          :workspace-id="workspace.id"
          :custom-fields="customFields ?? []"
          :mentions="mentions"
          :attachments="attachments"
        />
        <AutomationSourceNote
          v-if="entry.automation"
          :workspace-slug="workspace.slug"
          :source="entry.automation"
          :can-open="canReadIn(item.listId)"
          class="mt-1"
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
