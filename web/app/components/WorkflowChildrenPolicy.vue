<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { transitionRequirementMessages } from "~/messages/transitionRequirements";
import { workflowMessages } from "~/messages/workflows";

/** What the open workflow does about unfinished sub-items. With `canManage`, it can be changed. */
const props = defineProps<{
  workspaceId: string;
  workflow: Workflow;
  canManage: boolean;
  change: ChangeWorkflow;
}>();

const messages = useMessages(transitionRequirementMessages);
const workflowTexts = useMessages(workflowMessages);
const { describeApiError } = useApiErrorMessages();
const { changeDetails } = useWorkflowRequests(props.workspaceId);
const titleId = useId();
const wasSaved = ref(false);

const { content, isEdited, contested, isContested, save, discard } = useRebasedEdit<
  Pick<WorkflowSettings, "childrenPolicy">
>(() => ({ childrenPolicy: props.workflow.childrenPolicy }));
reportUnsavedEdits(computed(() => props.canManage && isEdited.value));

const chosen = computed({
  get: () => content.value.childrenPolicy,
  set: (childrenPolicy) => {
    content.value = { childrenPolicy };
  },
});
const storedHint = computed(() => {
  const stored = contested.value.childrenPolicy;
  return stored && messages.value.policy.storedNow(messages.value.policy.options[stored]);
});

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (!isEdited.value) return;
  wasSaved.value = false;
  await save((edits) => props.change((current) => changeDetails(current, edits)));
  wasSaved.value = true;
});
const problem = computed(() => {
  if (isRefusal(error.value, "WORKFLOW_CHANGED") || (!error.value && isContested.value)) {
    return workflowTexts.value.changedMeanwhile;
  }
  return error.value ? describeApiError(error.value) : undefined;
});

function handleDiscard(): void {
  discard();
  error.value = undefined;
}
</script>

<template>
  <section :aria-labelledby="titleId" class="max-w-3xl space-y-4">
    <div class="space-y-1">
      <h2 :id="titleId" class="text-xl font-semibold">{{ messages.policy.title }}</h2>
      <p class="text-sm text-muted-foreground">{{ messages.policy.detail }}</p>
    </div>

    <p v-if="!canManage" class="text-sm">
      <span class="font-medium">{{ messages.policy.options[workflow.childrenPolicy] }}:</span>
      {{ messages.policy.meanings[workflow.childrenPolicy] }}
    </p>
    <form v-else class="space-y-5" @submit.prevent="submit">
      <Alert v-if="problem" variant="destructive">
        <CircleAlert aria-hidden="true" />
        <AlertDescription>{{ problem }}</AlertDescription>
      </Alert>
      <ChoiceGroup
        v-model="chosen"
        :name="messages.policy.name"
        :options="messages.policy.options"
        :hint="storedHint"
      />
      <dl class="space-y-1 text-sm">
        <div v-for="(meaning, policy) in messages.policy.meanings" :key="policy">
          <dt class="inline font-medium">{{ messages.policy.options[policy] }}:</dt>
          {{ " " }}
          <dd class="inline text-muted-foreground">{{ meaning }}</dd>
        </div>
      </dl>
      <div class="flex flex-wrap items-center gap-3">
        <Button
          type="submit"
          class="touch-target aria-disabled:opacity-50"
          :aria-disabled="isSubmitting || !isEdited"
        >
          {{ isSubmitting ? messages.policy.submitting : messages.policy.submit }}
        </Button>
        <Button
          v-if="isEdited"
          type="button"
          variant="outline"
          class="touch-target"
          @click="handleDiscard"
        >
          {{ workflowTexts.workflow.discard }}
        </Button>
        <p v-if="isEdited" class="text-sm">{{ workflowTexts.workflow.unsaved }}</p>
        <p v-else-if="wasSaved" role="status" class="text-sm">{{ messages.policy.saved }}</p>
      </div>
    </form>
    <p class="text-sm">{{ messages.policy.mandatory }}</p>
  </section>
</template>
