<script setup lang="ts">
import { CircleAlert, TriangleAlert } from "@lucide/vue";

import { approvalMessages } from "~/messages/approvals";
import { transitionRequirementMessages } from "~/messages/transitionRequirements";
import { workflowMessages } from "~/messages/workflows";

/**
 * What the selected transition requires of a work item. With `canManage`, the requirements can be changed
 * and are saved together. `edits` keeps what is not saved while the user looks at another transition.
 */
const props = defineProps<{
  workspaceId: string;
  transition: WorkflowTransition;
  canManage: boolean;
  /** Every role of the workspace, who can review. `undefined` until they are loaded. */
  roles: ApprovalOffer["roles"] | undefined;
  edits: RequirementEdits;
  change: ChangeWorkflow;
}>();
/** The API refused reviewers, so `roles` can be out of date. */
const emit = defineEmits<{ outdated: [] }>();

const messages = useMessages(transitionRequirementMessages);
const workflowTexts = useMessages(workflowMessages);
const approvalTexts = useMessages(approvalMessages);
const { describeApiError } = useApiErrorMessages();
const { describeRequirement } = useRequirementTexts(props.workspaceId);
const { reload: reloadCustomFields } = useCustomFields(props.workspaceId);
const { reload: reloadRelationshipKinds } = useRelationshipKinds(props.workspaceId);
const { changeRequirements } = useWorkflowRequests(props.workspaceId);
const titleId = useId();
const heading = useTemplateRef("heading");
const approvalFields = useTemplateRef("approvalFields");

// Saving replaces all of them, so nobody can do it who does not see all.
const canEdit = computed(
  () => props.canManage && !props.transition.requirements.some(hidesAnything),
);
const requirements = computed<readonly DescribedRequirement[]>(() =>
  canEdit.value ? props.edits.read(props.transition) : props.transition.requirements,
);
/** The approval as the user edits it, and as it is stored. */
const approval = computed(
  () => props.edits.read(props.transition).find(({ kind }) => kind === "approval")?.approval,
);
const storedPolicy = computed(
  () => props.transition.requirements.find(({ kind }) => kind === "approval")?.approval,
);
const endsApprovals = computed(
  () =>
    canEdit.value &&
    !isSameApprovalPolicy(
      approval.value,
      storedPolicy.value && toApprovalPolicyDraft(storedPolicy.value),
    ),
);
/** The steps as the user last tried to save them, and what is wrong with those. */
const attempt = shallowRef<{
  steps: readonly ApprovalStepDraft[];
  problems: ApprovalStepProblem[];
}>({ steps: [], problems: [] });
const isEdited = computed(
  () => canEdit.value && props.edits.editedIds.value.has(props.transition.id),
);
/** What the user did last, which is read out. */
const outcome = shallowRef<
  { kind: "saved" } | { kind: "added" | "removed"; requirement: DescribedRequirement }
>();
const notice = computed(() => {
  if (!outcome.value) return "";
  const { edit } = messages.value;
  if (outcome.value.kind === "saved") return edit.saved;
  return edit[outcome.value.kind](describeRequirement(outcome.value.requirement));
});

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (!isEdited.value) return;
  outcome.value = undefined;
  const steps = approval.value?.steps ?? [];
  const contents = toRequirementContents(props.edits.read(props.transition));
  try {
    await props.change((current) => changeRequirements(current, props.transition.id, contents));
  } catch (failure) {
    // Somebody may have deleted what a requirement is about, which the form then no longer offers.
    if (isRefusal(failure, "VALIDATION_FAILED")) {
      attempt.value = { steps, problems: readPolicyStepProblems(rejectedFields(failure)) };
      emit("outdated");
      await Promise.all([
        reloadCustomFields(),
        reloadRelationshipKinds(),
        approvalFields.value?.reload(),
      ]);
    }
    throw failure;
  }
  outcome.value = { kind: "saved" };
});
const controlTexts = computed(() => {
  const { save, saving, discard, unsaved } = messages.value.edit;
  return { submit: save, submitting: saving, discard, unsaved };
});
const problem = computed(() => {
  if (isRefusal(error.value, "WORKFLOW_CHANGED")) return workflowTexts.value.changedMeanwhile;
  if (rejectedFields(error.value).length > 0) {
    // The text beside the step says it.
    return attempt.value.problems.length > 0 ? undefined : messages.value.edit.invalid;
  }
  if (error.value) return describeApiError(error.value);
  return props.edits.isContested(props.transition.id)
    ? workflowTexts.value.changedMeanwhile
    : undefined;
});

/** The API judges only steps that are filled in. */
async function handleSubmit(event: Event): Promise<void> {
  const form = event.currentTarget;
  const steps = approval.value?.steps ?? [];
  attempt.value = { steps, problems: findIncompleteSteps(steps) };
  if (attempt.value.problems.length === 0) return submit(event);
  await nextTick();
  if (form instanceof HTMLFormElement) focusFirstInvalidField(form);
}

function changeApproval(changed: ApprovalPolicyDraft): void {
  if (isSubmitting.value) return;
  const edited = props.edits
    .read(props.transition)
    .map((each) => (each.kind === "approval" ? { ...each, approval: changed } : each));
  props.edits.edit(props.transition, edited);
  outcome.value = undefined;
}

function add(requirement: EditedRequirement): void {
  if (isSubmitting.value) return;
  props.edits.edit(props.transition, [...props.edits.read(props.transition), requirement]);
  outcome.value = { kind: "added", requirement };
}

function remove(requirement: DescribedRequirement): void {
  if (isSubmitting.value) return;
  const subject = toRequirementSubject(requirement);
  const kept = props.edits
    .read(props.transition)
    .filter((each) => toRequirementSubject(each) !== subject);
  props.edits.edit(props.transition, kept);
  outcome.value = { kind: "removed", requirement };
  // The button that has the focus goes.
  heading.value?.focus();
}

function handleDiscard(): void {
  props.edits.discard(props.transition.id);
  error.value = undefined;
  outcome.value = undefined;
  heading.value?.focus();
}
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4 text-sm">
    <div class="space-y-1">
      <h4 :id="titleId" ref="heading" tabindex="-1" class="font-medium">{{ messages.title }}</h4>
      <p v-if="requirements.length > 0" class="text-muted-foreground">{{ messages.detail }}</p>
    </div>

    <p v-if="requirements.length === 0">{{ messages.none }}</p>
    <TransitionRequirementList
      v-else
      v-slot="{ requirement }"
      :workspace-id="workspaceId"
      :requirements="requirements"
    >
      <Button
        v-if="canEdit"
        type="button"
        variant="outline"
        size="sm"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting"
        :aria-label="`${messages.edit.remove}: ${describeRequirement(requirement)}`"
        @click="remove(requirement)"
      >
        {{ messages.edit.remove }}
      </Button>
    </TransitionRequirementList>

    <template v-if="canEdit">
      <div class="space-y-3">
        <h5 class="font-medium">{{ messages.edit.add }}</h5>
        <p v-if="requirements.length >= MOST_REQUIREMENTS">
          {{ messages.edit.full(MOST_REQUIREMENTS) }}
        </p>
        <TransitionRequirementCreation
          v-else
          :workspace-id="workspaceId"
          :existing="edits.read(transition)"
          @add="add"
        />
      </div>

      <p role="status" :class="notice ? 'wrap-anywhere' : 'sr-only'">{{ notice }}</p>
      <form class="space-y-4" novalidate @submit.prevent="handleSubmit">
        <TransitionApprovalFields
          v-if="approval"
          ref="approvalFields"
          :model-value="approval"
          :workspace-id="workspaceId"
          :stored="storedPolicy"
          :roles="roles"
          :refused="attempt.steps"
          :problems="attempt.problems"
          @update:model-value="changeApproval"
        />
        <Alert v-if="endsApprovals" variant="warning">
          <TriangleAlert aria-hidden="true" />
          <AlertDescription>{{ approvalTexts.policy.ends }}</AlertDescription>
        </Alert>
        <Alert v-if="problem" variant="destructive">
          <CircleAlert aria-hidden="true" />
          <AlertDescription>{{ problem }}</AlertDescription>
        </Alert>
        <EditControls
          :texts="controlTexts"
          :is-edited="isEdited"
          :is-submitting="isSubmitting"
          @discard="handleDiscard"
        />
      </form>
    </template>
    <section v-else-if="storedPolicy" :aria-label="approvalTexts.policy.title" class="space-y-3">
      <h5 class="font-medium">{{ approvalTexts.policy.title }}</h5>
      <TransitionApproval :policy="storedPolicy" />
    </section>
  </section>
</template>
