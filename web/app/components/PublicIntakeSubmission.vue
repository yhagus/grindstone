<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { intakeMessages } from "~/messages/intake";
import { publicFormMessages } from "~/messages/publicForms";

/**
 * Fills in the published form behind `token` and sends one request. After a refusal, everything stays as it was, also
 * when the form is closed meanwhile. Key it by the token.
 */
const props = defineProps<{ token: string; openedForm: PublicIntakeForm }>();

const messages = useMessages(intakeMessages);
const publicTexts = useMessages(publicFormMessages);
const { describeSubmissionRefusal } = useIntakeRefusals();
const describeAnswer = useAnswerTexts();
const uncertaintyId = useId();
const titleField = useTemplateRef("titleField");
const doneHeading = useTemplateRef("doneHeading");

const {
  form,
  questions,
  draft,
  files,
  addFiles,
  removeFile,
  retryFile,
  hasSentAnswers,
  isBusy,
  outcome,
  send,
  changeAnswers,
  startAnother,
} = usePublicIntakeSubmission(props.token, props.openedForm);
const { title, answers, refused, isUncertain } = draft;
reportUnsavedEdits(computed(() => draft.isEdited.value || files.value.length > 0));

const isClosed = computed(() => outcome.value === "closed" || outcome.value === "closedUncertain");
/** A form that needs a file is of no use while the installation takes none. */
const isUsable = computed(
  () => form.value.attachments !== "required" || form.value.fileLimits !== undefined,
);

const { error, submit } = useFormSubmission(async () => {
  await send();
  if (outcome.value !== "submitted") return;
  await nextTick();
  doneHeading.value?.focus();
});

async function handleRetry(file: PublicIntakeFile): Promise<void> {
  error.value = undefined;
  await retryFile(file);
}

/** The button that led here is gone, and the first field is where the user goes on. */
async function focusTitle(): Promise<void> {
  await nextTick();
  titleField.value?.querySelector("input")?.focus();
}
async function handleChange(): Promise<void> {
  error.value = undefined;
  changeAnswers();
  await focusTitle();
}
async function handleAnother(): Promise<void> {
  startAnother();
  await focusTitle();
}

const titleError = computed(() =>
  rejectedFields(error.value).includes("title")
    ? messages.value.submission.titleInvalid
    : undefined,
);
const problem = computed(() => {
  const { value: end } = outcome;
  if (end === "fileNotSent" || end === "filesLost" || end === "draftGone") {
    return publicTexts.value[end];
  }
  if (!error.value || titleError.value) return undefined;
  if (isRefusal(error.value, "RATE_LIMITED")) return publicTexts.value.rateLimited;
  // Something in between, such as a proxy, can refuse the size with its own answer.
  const isTooLarge = error.value instanceof ApiError && error.value.status === PAYLOAD_TOO_LARGE;
  if (isTooLarge || isRefusal(error.value, "BAD_REQUEST")) return publicTexts.value.tooLarge;
  return describeSubmissionRefusal(error.value, refused.value, questions.value);
});
const buttonText = computed(() => {
  const { submitting, sendAgain, submit: submitText } = messages.value.submission;
  if (isBusy.value) return submitting;
  return isUncertain.value ? sendAgain : submitText;
});

/** What the user entered, in words. */
const entries = computed(() => [
  ...(title.value.trim()
    ? [{ label: messages.value.submission.title, text: title.value.trim() }]
    : []),
  ...questions.value.flatMap((question) => {
    const field = toQuestionField(question, question.id);
    const text = describeAnswer(field, answers.value[question.id] ?? null);
    return text ? [{ label: question.label, text }] : [];
  }),
]);
</script>

<template>
  <div v-if="outcome === 'submitted'" class="max-w-xl space-y-4">
    <div class="space-y-1">
      <h2 ref="doneHeading" tabindex="-1" class="text-xl font-semibold outline-none">
        {{ publicTexts.done }}
      </h2>
      <p class="text-sm">{{ publicTexts.doneDetail }}</p>
    </div>
    <Button type="button" variant="outline" class="touch-target" @click="handleAnother">
      {{ publicTexts.another }}
    </Button>
  </div>

  <PublicIntakeClosed
    v-else-if="isClosed"
    :entries="entries"
    :is-uncertain="outcome === 'closedUncertain'"
  />

  <!-- The API validates the fields, so the browser's own messages are turned off. -->
  <form v-else class="max-w-xl space-y-6" novalidate @submit.prevent="submit">
    <!-- What the API has already, or may have, stays the same until the request is complete. -->
    <fieldset
      :disabled="isBusy || isUncertain || hasSentAnswers"
      class="space-y-5 disabled:opacity-60"
    >
      <legend class="sr-only">{{ form.name }}</legend>
      <div ref="titleField">
        <TextField
          v-model="title"
          :label="messages.submission.title"
          name="request-title"
          autocomplete="off"
          :hint="messages.submission.titleHint"
          :error="titleError"
        />
      </div>
      <IntakeQuestionInputs v-model="answers" :questions="questions" :refused="refused" />
    </fieldset>
    <div v-if="hasSentAnswers && !isBusy && !isUncertain" class="space-y-2 text-sm">
      <p>{{ publicTexts.answersSent }}</p>
      <Button type="button" variant="outline" size="sm" class="touch-target" @click="handleChange">
        {{ publicTexts.changeAnswers }}
      </Button>
    </div>
    <PublicIntakeFiles
      v-if="form.attachments !== 'none'"
      :form="form"
      :files="files"
      :is-locked="isBusy || isUncertain"
      :add="addFiles"
      @remove="removeFile"
      @retry="handleRetry"
    />
    <Alert v-if="isUncertain && !isBusy">
      <CircleAlert aria-hidden="true" />
      <AlertDescription :id="uncertaintyId">{{ messages.submission.uncertain }}</AlertDescription>
    </Alert>
    <Alert v-else-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <Button
      v-if="isUsable"
      type="submit"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isBusy"
      :aria-describedby="isUncertain ? uncertaintyId : undefined"
    >
      {{ buttonText }}
    </Button>
    <p role="status" class="sr-only">{{ isBusy ? messages.submission.submitting : "" }}</p>
  </form>
</template>
