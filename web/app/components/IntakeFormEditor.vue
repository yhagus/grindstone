<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { intakeMessages } from "~/messages/intake";

/**
 * Changes an intake form. The API refuses an edit that started before somebody else's change. This then shows
 * the current form with the edit on top.
 */
const props = defineProps<{
  workspaceId: string;
  projectId: string;
  form: IntakeForm;
  change: (updatedAt: string, edits: IntakeFormEdits) => Promise<IntakeForm>;
  load: () => Promise<IntakeForm>;
  show: (current: IntakeForm) => Promise<void>;
}>();

const messages = useMessages(intakeMessages);
const { content, isEdited, contested, isContested, save, discard } = useRebasedEdit(
  () => readIntakeFormContent(props.form),
  rebaseIntakeForm,
);
reportUnsavedEdits(isEdited);
const wasSaved = ref(false);
const { refused, note, explain, clear } = useIntakeFormRefusals(() => content.value);

const unaskedIds = computed(() =>
  props.form.questions.filter(({ isAsked }) => !isAsked).map(({ id }) => id),
);

/** Ends once the property has the state after that, also after a refusal. */
async function send(edits: Partial<IntakeFormContent>): Promise<void> {
  try {
    await props.show(await props.change(props.form.updatedAt, toIntakeFormEdits(edits)));
  } catch (failure) {
    const isOutdated =
      isRefusal(failure, "INTAKE_FORM_CHANGED") || isRefusal(failure, "INTAKE_FORM_ARCHIVED");
    if (isOutdated) await props.show(await props.load());
    throw failure;
  } finally {
    await nextTick();
  }
}

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  if (!isEdited.value) return;
  wasSaved.value = false;
  await note(() => save(send));
  wasSaved.value = true;
});
const problem = computed(() => {
  if (error.value) return explain(error.value);
  return isContested.value ? messages.value.refused.changedMeanwhile : undefined;
});

function handleDiscard(): void {
  discard();
  error.value = undefined;
  clear();
}
</script>

<template>
  <!-- The API validates the fields, so the browser's own messages are turned off. -->
  <form class="space-y-8" novalidate @submit.prevent="submit">
    <IntakeFormFields
      v-model="content"
      :workspace-id="workspaceId"
      :project-id="projectId"
      :refused="refused"
      :stored="contested"
      :unasked-ids="unaskedIds"
      :is-list-missing="!form.destination?.id"
    />
    <div class="max-w-3xl space-y-4">
      <Alert v-if="problem" variant="destructive">
        <CircleAlert aria-hidden="true" />
        <AlertDescription>{{ problem }}</AlertDescription>
      </Alert>
      <EditControls
        :texts="messages.edit"
        :is-edited="isEdited"
        :was-saved="wasSaved"
        :is-submitting="isSubmitting"
        @discard="handleDiscard"
      />
    </div>
  </form>
</template>
