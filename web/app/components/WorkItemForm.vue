<script setup lang="ts">
import { workItemMessages } from "~/messages/workItems";

/**
 * Creates a work item in a list, for whoever may do that there. It loads what the list offers and says why
 * when that is nothing. Unsaved input is reported to the page with `reportUnsavedEdits()`. With `parentId`,
 * the work item becomes a sub-item. `sendInTurn` is then `changeBeside()` of the open parent, which gets
 * another `updatedAt`.
 */
const props = defineProps<{
  workspaceId: string;
  listId: string;
  parentId?: string;
  sendInTurn?: OpenWorkItem["changeBeside"];
}>();
/** What the user entered. Bind it to keep that for the form of another list. */
const entered = defineModel<Partial<NewWorkItem>>("entered", { default: () => ({}) });
const emit = defineEmits<{ created: [item: WorkItem]; edited: [isEdited: boolean] }>();

const messages = useMessages(workItemMessages);
const { form, failure, reload } = useWorkItemForm(props.workspaceId, props.listId);
</script>

<template>
  <WorkItemFormFields
    v-if="form"
    v-model:entered="entered"
    :workspace-id="workspaceId"
    :list-id="listId"
    :parent-id="parentId"
    :send-in-turn="sendInTurn"
    :form="form"
    :reload-form="reload"
    @created="emit('created', $event)"
    @edited="emit('edited', $event)"
  />
  <ListWithoutWorkflow v-else-if="isRefusal(failure, 'LIST_WITHOUT_WORKFLOW')" :list-id="listId" />
  <LoadFailure v-else-if="failure" :error="failure" @retry="reload" />
  <p v-else role="status" class="text-sm text-muted-foreground">{{ messages.create.loading }}</p>
</template>
