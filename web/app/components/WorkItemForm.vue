<script setup lang="ts">
import { workItemMessages } from "~/messages/workItems";

/**
 * Creates a work item in a list, for whoever may do that there. It loads what the list offers and says why
 * when that is nothing. Unsaved input is reported to the page with `reportUnsavedEdits()`.
 */
const props = defineProps<{ workspaceId: string; listId: string }>();
const emit = defineEmits<{ created: [item: WorkItem]; edited: [isEdited: boolean] }>();

const messages = useMessages(workItemMessages);
const { form, failure, reload } = useWorkItemForm(props.workspaceId, props.listId);
</script>

<template>
  <WorkItemFormFields
    v-if="form"
    :workspace-id="workspaceId"
    :list-id="listId"
    :form="form"
    :reload-form="reload"
    @created="emit('created', $event)"
    @edited="emit('edited', $event)"
  />
  <ListWithoutWorkflow v-else-if="isRefusal(failure, 'LIST_WITHOUT_WORKFLOW')" :list-id="listId" />
  <LoadFailure v-else-if="failure" :error="failure" @retry="reload" />
  <p v-else role="status" class="text-sm text-muted-foreground">{{ messages.create.loading }}</p>
</template>
