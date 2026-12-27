<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { workflowMessages } from "~/messages/workflows";

/** Changes the name and description of the open workflow. */
const props = defineProps<{ workspaceId: string; workflow: Workflow; change: ChangeWorkflow }>();

const messages = useMessages(workflowMessages);
const { changeDetails } = useWorkflowRequests(props.workspaceId);
const wasSaved = ref(false);

const {
  content: details,
  isEdited,
  contested,
  isContested,
  save,
  discard,
} = useRebasedEdit<WorkflowDetails>(() => {
  const { name, description } = props.workflow;
  return { name, description };
});
reportUnsavedEdits(isEdited);

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (!isEdited.value) return;
  wasSaved.value = false;
  await save((edits) => props.change((current) => changeDetails(current, edits)));
  wasSaved.value = true;
});
const {
  name: nameError,
  description: descriptionError,
  problem: refusal,
} = useWorkflowErrors(error);
const problem = computed(
  () => refusal.value ?? (isContested.value ? messages.value.changedMeanwhile : undefined),
);

function handleDiscard(): void {
  discard();
  error.value = undefined;
}
</script>

<template>
  <!-- The API validates the fields, so the browser's own messages are turned off. -->
  <form class="max-w-lg space-y-5" novalidate @submit.prevent="submit">
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <WorkflowFields
      v-model="details"
      :name-error="nameError"
      :description-error="descriptionError"
      :stored="contested"
    />
    <div class="flex flex-wrap items-center gap-3">
      <Button
        type="submit"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting || !isEdited"
      >
        {{ isSubmitting ? messages.workflow.submitting : messages.workflow.submit }}
      </Button>
      <Button
        v-if="isEdited"
        type="button"
        variant="outline"
        class="touch-target"
        @click="handleDiscard"
      >
        {{ messages.workflow.discard }}
      </Button>
      <p v-if="isEdited" class="text-sm">{{ messages.workflow.unsaved }}</p>
      <p v-else-if="wasSaved" role="status" class="text-sm">{{ messages.workflow.saved }}</p>
    </div>
  </form>
</template>
