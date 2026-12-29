<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { approvalMessages } from "~/messages/approvals";

/**
 * Sends the steps of an approval, for a new request as for another submission of one. After a refusal, everything
 * that the user entered stays. The slot holds what else the request needs, above the steps.
 */
const props = defineProps<{
  workspaceId: string;
  itemId: string;
  /** What the form begins with. */
  start: readonly ApprovalStepDraft[];
  known?: KnownReviewers;
  /** The approval that the transition requires, whose steps nobody can change here. What the user entered waits. */
  policy?: ApprovalPolicy;
  /** Somebody besides the user who cannot decide, because they asked for the approval. */
  requesterId?: string;
  submitLabel: string;
  /** Whether the user entered something in the slot. */
  hasOtherInput?: boolean;
  /** Returns whether the fields in the slot can be sent, and marks what is missing there. */
  checkOthers?: () => boolean;
  /** Why nothing can be sent any more. */
  blocked?: string;
  /** Without steps when the transition brings its own. */
  send: (steps?: ApprovalStepDefinition[]) => Promise<void>;
  /** Explains a refusal. `undefined` when the slot does that. */
  explain: (error: unknown) => string | undefined;
}>();
const emit = defineEmits<{ closed: [] }>();
defineSlots<{ default?(): unknown }>();

const messages = useMessages(approvalMessages);
const {
  answer: reviewers,
  failure,
  reload: reloadReviewers,
} = useSharedAnswer(
  `workspace:${props.workspaceId}:work-item:${props.itemId}:approval-reviewers`,
  useApprovalCalls(props.workspaceId, props.itemId).loadReviewers,
);
const offer = computed((): ApprovalOffer | undefined => {
  if (!reviewers.value) return undefined;
  const { people, roles } = reviewers.value;
  const others = people.filter(({ id }) => id !== props.requesterId);
  // The API offers only roles that one of the people holds, so without others the requester holds them all.
  return { people: others, roles: others.length > 0 ? roles : [] };
});

const steps = shallowRef(props.start);
/** The steps as the user last tried to send them, and what is wrong with those. */
const attempt = shallowRef<{
  steps: readonly ApprovalStepDraft[];
  problems: ApprovalStepProblem[];
}>({ steps: [], problems: [] });

const isEdited = computed(() => props.hasOtherInput || !isSameApproval(steps.value, props.start));
reportUnsavedEdits(isEdited);

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  const { value: sent } = steps;
  try {
    await props.send(props.policy ? undefined : toApprovalStepDefinitions(sent));
  } catch (refusal) {
    const problems = readApprovalStepProblems(rejectedFields(refusal));
    attempt.value = { steps: sent, problems };
    // Somebody on offer can have lost access or a role since.
    if (problems.length > 0) await reloadReviewers();
    throw refusal;
  }
});
const problem = computed(() => {
  if (!error.value || attempt.value.problems.length > 0 || props.blocked) return undefined;
  return props.explain(error.value);
});

/** Whether everything is there that the user needs to fill in the form. */
const canSend = computed(() => !props.blocked && Boolean(props.policy ?? offer.value));

async function handleSubmit(event: Event): Promise<void> {
  if (!canSend.value) return;
  const form = event.currentTarget;
  const problems = props.policy ? [] : findIncompleteSteps(steps.value);
  attempt.value = { steps: steps.value, problems };
  const areOthersReady = props.checkOthers?.() ?? true;
  if (areOthersReady && attempt.value.problems.length === 0) return submit(event);
  await nextTick();
  if (form instanceof HTMLFormElement) focusFirstInvalidField(form);
}

const frame = useTemplateRef("frame");
// The button that opened the form is gone, and the focus with it.
onMounted(() => {
  const control = frame.value?.querySelector<HTMLElement>("select, input, [role='checkbox']");
  (control ?? frame.value)?.focus();
});

function close(): void {
  if (!isSubmitting.value) emit("closed");
}
</script>

<template>
  <!-- The form says itself what is wrong, so the browser's own messages are turned off. -->
  <form
    ref="frame"
    tabindex="-1"
    :aria-label="submitLabel"
    class="max-w-2xl space-y-4 rounded-md border p-3 outline-none focus-visible:ring-2"
    novalidate
    @submit.prevent="handleSubmit"
  >
    <slot />
    <template v-if="policy">
      <p class="text-muted-foreground">
        {{ messages.create.dictated }} {{ messages.create.asking }}
      </p>
      <TransitionApproval :policy="policy" />
    </template>
    <LoadFailure v-else-if="failure" :error="failure" @retry="reloadReviewers" />
    <p v-else-if="!offer" role="status" class="text-muted-foreground">
      {{ messages.edit.loading }}
    </p>
    <template v-else>
      <p class="text-muted-foreground">{{ messages.create.asking }}</p>
      <ApprovalStepFields
        v-model="steps"
        :offer="offer"
        :known="known"
        :refused="attempt.steps"
        :problems="attempt.problems"
      />
    </template>
    <Alert v-if="blocked ?? problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ blocked ?? problem }}</AlertDescription>
    </Alert>
    <div class="flex flex-wrap gap-2">
      <Button
        v-if="canSend"
        type="submit"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting"
      >
        {{ isSubmitting ? messages.create.submitting : submitLabel }}
      </Button>
      <Button
        type="button"
        variant="outline"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting"
        @click="close"
      >
        {{ isEdited ? messages.create.discard : messages.create.cancel }}
      </Button>
    </div>
  </form>
</template>
