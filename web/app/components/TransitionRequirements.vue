<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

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
  edits: RequirementEdits;
  change: ChangeWorkflow;
}>();

const messages = useMessages(transitionRequirementMessages);
const workflowTexts = useMessages(workflowMessages);
const { describeApiError } = useApiErrorMessages();
const { describeRequirement } = useRequirementTexts(props.workspaceId);
const { reload: reloadCustomFields } = useCustomFields(props.workspaceId);
const { reload: reloadRelationshipKinds } = useRelationshipKinds(props.workspaceId);
const { changeRequirements } = useWorkflowRequests(props.workspaceId);
const titleId = useId();
const heading = useTemplateRef("heading");

// Saving replaces all of them, so nobody can do it who does not see all.
const canEdit = computed(
  () => props.canManage && !props.transition.requirements.some(({ isHidden }) => isHidden),
);
const requirements = computed<readonly DescribedRequirement[]>(() =>
  canEdit.value ? props.edits.read(props.transition) : props.transition.requirements,
);
const isEdited = computed(
  () => canEdit.value && props.edits.editedIds.value.has(props.transition.id),
);
/** What the user did last, which is read out. */
const outcome = shallowRef<
  { kind: "saved" } | { kind: "added" | "removed"; requirement: RequirementContent }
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
  try {
    await props.change((current) =>
      changeRequirements(current, props.transition.id, [...props.edits.read(props.transition)]),
    );
  } catch (failure) {
    // Somebody may have deleted what a requirement is about, which the form then no longer offers.
    if (isRefusal(failure, "VALIDATION_FAILED")) {
      await Promise.all([reloadCustomFields(), reloadRelationshipKinds()]);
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
  if (rejectedFields(error.value).length > 0) return messages.value.edit.invalid;
  if (error.value) return describeApiError(error.value);
  return props.edits.isContested(props.transition.id)
    ? workflowTexts.value.changedMeanwhile
    : undefined;
});

function add(requirement: RequirementContent): void {
  if (isSubmitting.value) return;
  props.edits.edit(props.transition, [...requirements.value, requirement]);
  outcome.value = { kind: "added", requirement };
}

function remove(requirement: RequirementContent): void {
  if (isSubmitting.value) return;
  const subject = toRequirementSubject(requirement);
  const kept = requirements.value.filter((each) => toRequirementSubject(each) !== subject);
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
          :existing="requirements"
          @add="add"
        />
      </div>

      <p role="status" :class="notice ? 'wrap-anywhere' : 'sr-only'">{{ notice }}</p>
      <form class="space-y-4" @submit.prevent="submit">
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
  </section>
</template>
