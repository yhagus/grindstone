<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { workflowMessages } from "~/messages/workflows";

/** Adds a status to the open workflow, as long as there is room for one. */
const props = defineProps<{
  workspaceId: string;
  workflow: Workflow;
  categories: readonly StatusCategory[];
  change: ChangeWorkflow;
}>();

const messages = useMessages(workflowMessages);
const { addStatus } = useWorkflowRequests(props.workspaceId);

const content = shallowRef(startStatus(props.categories));
/** The name of the status that was added last. */
const createdName = ref<string>();
const isFull = computed(() => props.workflow.statuses.length >= MOST_WORKFLOW_STATUSES);

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (isFull.value) return;
  createdName.value = undefined;
  const sent = content.value;
  const { statuses } = await props.change((current) => addStatus(current, sent));
  createdName.value = statuses.at(-1)?.name;
  // The user may have typed on while the request was on its way.
  if (content.value === sent) content.value = startStatus(props.categories);
});
const { fields: fieldErrors, problem } = useWorkflowStatusErrors(error);
</script>

<template>
  <!-- The API validates the fields, so the browser's own messages are turned off. -->
  <form class="max-w-lg space-y-5" novalidate @submit.prevent="submit">
    <Alert v-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <WorkflowStatusFields v-model="content" :categories="categories" :errors="fieldErrors" />
    <p v-if="isFull" role="status" class="text-sm">
      {{ messages.status.full(MOST_WORKFLOW_STATUSES) }}
    </p>
    <div class="flex flex-wrap items-center gap-3">
      <Button
        type="submit"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting || isFull"
      >
        {{ isSubmitting ? messages.status.submitting : messages.status.create }}
      </Button>
      <p v-if="createdName" role="status" class="text-sm wrap-anywhere">
        {{ messages.status.created(createdName) }}
      </p>
    </div>
  </form>
</template>
