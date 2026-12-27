<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { accessManagementMessages } from "~/messages/accessManagement";
import { workflowMessages } from "~/messages/workflows";

/** Changes a status of the open workflow. Its ID stays, so everything that refers to it does too. */
const props = defineProps<{
  workspaceId: string;
  status: WorkflowStatus;
  categories: readonly StatusCategory[];
  change: ChangeWorkflow;
}>();
const emit = defineEmits<{
  saved: [name: string];
  /** The user is done with the form. */
  close: [];
}>();

const messages = useMessages(workflowMessages);
const common = useMessages(accessManagementMessages);
const { changeStatus } = useWorkflowRequests(props.workspaceId);

const { content, isEdited, contested, isContested, save } = useRebasedEdit<WorkflowStatusContent>(
  () => {
    const { name, color, categoryId } = props.status;
    return { name, color, categoryId };
  },
);
reportUnsavedEdits(isEdited);

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (!isEdited.value) return;
  await save((edits) => props.change((current) => changeStatus(current, props.status.id, edits)));
  emit("saved", props.status.name);
  // The user may have gone on while the request was on its way.
  if (!isEdited.value) emit("close");
});
const { fields: fieldErrors, problem: refusal } = useWorkflowStatusErrors(error);
const problem = computed(
  () => refusal.value ?? (isContested.value ? messages.value.changedMeanwhile : undefined),
);
</script>

<template>
  <!-- The API validates the fields, so the browser's own messages are turned off. -->
  <form class="space-y-5" novalidate @submit.prevent="submit">
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <WorkflowStatusFields
      v-model="content"
      :categories="categories"
      :errors="fieldErrors"
      :stored="contested"
    />
    <div class="flex flex-wrap gap-2">
      <Button
        type="submit"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting || !isEdited"
      >
        {{ isSubmitting ? messages.workflow.submitting : messages.workflow.submit }}
      </Button>
      <Button type="button" variant="outline" class="touch-target" @click="emit('close')">
        {{ common.cancel }}
      </Button>
    </div>
  </form>
</template>
