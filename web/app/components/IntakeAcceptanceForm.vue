<script setup lang="ts">
import { triageMessages } from "~/messages/triage";

/** Loads what the list offers for the work item of an accepted request, and says why when that is nothing. */
const props = defineProps<{
  workspaceId: string;
  listId: string;
  request: IntakeRequest;
  send: (values: IntakeAcceptanceValues) => Promise<void>;
  isLocked: boolean;
}>();
/** What the user entered, also for other lists. */
const entered = defineModel<Partial<NewWorkItem>>("entered", { required: true });

const messages = useMessages(triageMessages);
const { form, failure: formFailure, reload } = useWorkItemForm(props.workspaceId, props.listId);
const {
  entries: definedFields,
  failure: fieldsFailure,
  reload: reloadFields,
} = useCustomFields(props.workspaceId);
const failure = computed(() => formFailure.value ?? fieldsFailure.value);

async function reloadAll(): Promise<void> {
  await Promise.all([reload(), reloadFields()]);
}
// Somebody can give the list a workflow or another field meanwhile.
useLiveReload(props.workspaceId, reloadAll, { requests: 2 });
</script>

<template>
  <IntakeAcceptanceFields
    v-if="form && definedFields"
    v-model:entered="entered"
    :workspace-id="workspaceId"
    :list-id="listId"
    :request="request"
    :form="form"
    :defined-fields="definedFields"
    :reload-form="reloadAll"
    :send="send"
    :is-locked="isLocked"
  />
  <ListWithoutWorkflow v-else-if="isRefusal(failure, 'LIST_WITHOUT_WORKFLOW')" :list-id="listId" />
  <LoadFailure v-else-if="failure" :error="failure" @retry="reloadAll" />
  <p v-else role="status" class="text-sm text-muted-foreground">
    {{ messages.acceptance.loading }}
  </p>
</template>
