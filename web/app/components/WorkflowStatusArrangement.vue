<script setup lang="ts">
import { workflowMessages } from "~/messages/workflows";

/** The statuses of the open workflow for those who manage it: each can be edited, moved and removed. */
const props = defineProps<{
  workspaceId: string;
  workflow: Workflow;
  categories: readonly StatusCategory[];
  change: ChangeWorkflow;
}>();
/** The user wants to remove a status. */
const emit = defineEmits<{ retire: [statusId: string] }>();

const messages = useMessages(workflowMessages);
const { arrangeStatuses } = useWorkflowRequests(props.workspaceId);
const { describeApiError } = useApiErrorMessages();

const { arrangedIds, isEdited, isOutdated, move, continueFrom, discard } = useArrangement(() =>
  listStatusIds(props.workflow),
);
reportUnsavedEdits(isEdited);
const wasSaved = ref(false);
/** The status whose edit was saved last. */
const savedName = ref<string>();

const items = computed(() =>
  arrangedIds.value.flatMap((id) => {
    const status = props.workflow.statuses.find((known) => known.id === id);
    return status ? [{ id, label: status.name, status }] : [];
  }),
);

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (!isEdited.value) return;
  const sentIds = arrangedIds.value;
  try {
    await props.change((current) => arrangeStatuses(current, sentIds));
    wasSaved.value = true;
  } finally {
    // The page shows the current workflow now, also after a refusal.
    continueFrom(listStatusIds(props.workflow));
  }
});
const problem = computed(() => {
  const { orderChanged } = messages.value.status;
  if (isRefusal(error.value, "WORKFLOW_CHANGED")) return orderChanged;
  if (error.value) return describeApiError(error.value);
  return isOutdated.value ? orderChanged : undefined;
});

function listStatusIds({ statuses }: Workflow): string[] {
  return statuses.map(({ id }) => id);
}

function handleMove(statusId: string, step: -1 | 1): void {
  move(statusId, step);
  wasSaved.value = false;
}

function handleDiscard(): void {
  discard();
  error.value = undefined;
}
</script>

<template>
  <div class="space-y-4">
    <p role="status" :class="savedName ? 'text-sm wrap-anywhere' : 'sr-only'">
      {{ savedName && messages.status.saved(savedName) }}
    </p>
    <ArrangeableList
      :title="messages.status.order"
      :items="items"
      :empty="messages.status.empty"
      @move="handleMove"
    >
      <template #label="{ item }">
        <WorkflowStatusLabel :status="item.status" :categories="categories" />
      </template>
      <template #below="{ item }">
        <WorkflowStatusActions
          class="mt-1 ml-5"
          :workspace-id="workspaceId"
          :status="item.status"
          :categories="categories"
          :change="change"
          @saved="savedName = $event"
          @retire="emit('retire', item.id)"
        />
      </template>
    </ArrangeableList>
    <OrderControls
      v-if="items.length > 1"
      :is-edited="isEdited"
      :is-saved="wasSaved && !isEdited"
      :is-submitting="isSubmitting"
      :problem="problem"
      @submit="submit"
      @discard="handleDiscard"
    />
  </div>
</template>
