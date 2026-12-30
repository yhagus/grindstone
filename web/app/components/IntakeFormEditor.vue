<script setup lang="ts">
import { CircleAlert, TriangleAlert } from "@lucide/vue";

import { formPublicationMessages } from "~/messages/formPublication";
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
/** The user wants to see who can use the form without an account. */
const emit = defineEmits<{ accessChosen: [] }>();

const messages = useMessages(intakeMessages);
const publicationTexts = useMessages(formPublicationMessages);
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

const publicationStatus = computed(() => readPublicationStatus(props.form.publication));
/** Whether saving the changes closes the public link, because the user may not publish the form. */
const closesLink = computed(
  () =>
    isEdited.value &&
    !props.form.publication.canPublish &&
    ["open", "switchedOff"].includes(publicationStatus.value),
);
/** Whether the public link worked before the user saved the form. */
const wasLinkOpen = ref(false);
const hasClosedLink = computed(
  () =>
    wasSaved.value && !isEdited.value && wasLinkOpen.value && publicationStatus.value === "closed",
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
  wasLinkOpen.value = props.form.publication.isOpen;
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
      <Alert v-if="closesLink" variant="warning" role="status">
        <TriangleAlert aria-hidden="true" />
        <AlertDescription>{{ publicationTexts.closesLink }}</AlertDescription>
      </Alert>
      <EditControls
        :texts="messages.edit"
        :is-edited="isEdited"
        :was-saved="wasSaved"
        :is-submitting="isSubmitting"
        @discard="handleDiscard"
      />
      <Alert v-if="hasClosedLink" variant="warning">
        <TriangleAlert aria-hidden="true" />
        <AlertDescription class="space-y-2">
          <p>{{ publicationTexts.linkClosed }}</p>
          <Button
            type="button"
            variant="outline"
            size="sm"
            class="touch-target"
            @click="emit('accessChosen')"
          >
            {{ publicationTexts.showAccess }}
          </Button>
        </AlertDescription>
      </Alert>
    </div>
  </form>
</template>
