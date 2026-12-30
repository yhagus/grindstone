<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { intakeMessages } from "~/messages/intake";

/**
 * Fills in an intake form and makes one request of it. A request with files goes on at its own page, where a
 * reload finds it again. After a refusal, everything stays as it was.
 */
const props = defineProps<{
  workspace: { id: string; slug: string };
  project: PlanningProject;
  form: IntakeForm;
  request: (body: NewIntakeRequest) => Promise<IntakeRequest>;
  /** Loads the form again, which can ask something else by now. */
  reload: () => Promise<void>;
}>();

const messages = useMessages(intakeMessages);
const { describeApiError } = useApiErrorMessages();
const { describeIntakeRefusal } = useIntakeRefusals();
const profile = useLoadedProfile();
const openFromHere = useNavigationFromHere();
const filesId = useId();
const uncertaintyId = useId();
const doneHeading = useTemplateRef("doneHeading");

const { title, answers, hasFiles, isEdited, isUncertain, refused, send, restart } =
  useIntakeSubmission(
    () => props.form,
    (body) => props.request(body),
  );
/** The request that is handed over. */
const submitted = shallowRef<IntakeRequest>();
const isLeaving = ref(false);
reportUnsavedEdits(computed(() => isEdited.value && !isLeaving.value));

const intakePath = computed(() => toIntakePath(props.workspace.slug, props.project));

async function openWaiting({ id }: IntakeRequest): Promise<void> {
  rememberUnsubmittedRequest({
    userId: profile.value?.id ?? "",
    workspaceId: props.workspace.id,
    projectId: props.project.id,
    requestId: id,
  });
  // Nothing in the form is worth a question any more, which the page has to know before it is left.
  isLeaving.value = true;
  await nextTick();
  await openFromHere(`${intakePath.value}/requests/${id}`);
}

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  try {
    const made = await send();
    if (!made.submittedAt) return await openWaiting(made);
    submitted.value = made;
    // What is handed over is no unsaved edit any more.
    restart();
  } catch (failure) {
    // The form may be archived or ask something else since it was opened.
    if (isVerdict(failure)) await props.reload();
    throw failure;
  }
  await nextTick();
  doneHeading.value?.focus();
});

const titleError = computed(() =>
  rejectedFields(error.value).includes("title")
    ? messages.value.submission.titleInvalid
    : undefined,
);
const problem = computed(() => {
  if (!error.value || titleError.value) return undefined;
  if (isUncertain.value) return undefined;
  if (isRefusal(error.value, "SERVICE_UNAVAILABLE")) return messages.value.refused.withoutStorage;
  if (!isRefusal(error.value, "VALIDATION_FAILED")) {
    return describeIntakeRefusal(error.value) ?? describeApiError(error.value);
  }
  const isAnswerShown = props.form.questions.some(({ id }) =>
    refused.value?.questionIds.includes(id),
  );
  const { answersRefused, formChanged } = messages.value.submission;
  return isAnswerShown ? answersRefused : formChanged;
});
const buttonText = computed(() => {
  const { submitting, sendAgain, continueToFiles, submit: submitText } = messages.value.submission;
  if (isSubmitting.value) return submitting;
  if (isUncertain.value) return sendAgain;
  return hasFiles.value ? continueToFiles : submitText;
});
</script>

<template>
  <div v-if="submitted" class="max-w-xl space-y-4">
    <div class="space-y-1">
      <h2 ref="doneHeading" tabindex="-1" class="text-xl font-semibold outline-none">
        {{ messages.submission.done }}
      </h2>
      <p class="text-sm wrap-anywhere">{{ messages.submission.doneDetail(submitted.title) }}</p>
    </div>
    <div class="flex flex-wrap items-center gap-4 text-sm">
      <NuxtLink
        :to="`${intakePath}/requests/${submitted.id}`"
        class="inline-flex touch-target items-center rounded-sm font-medium underline underline-offset-4"
      >
        {{ messages.submission.openRequest }}
      </NuxtLink>
      <Button type="button" variant="outline" class="touch-target" @click="submitted = undefined">
        {{ messages.submission.another }}
      </Button>
    </div>
  </div>

  <!-- The API validates the fields, so the browser's own messages are turned off. -->
  <form v-else class="max-w-xl space-y-6" novalidate @submit.prevent="submit">
    <!-- What was sent without an answer has to stay the same until there is one. -->
    <fieldset :disabled="isUncertain" class="space-y-5 disabled:opacity-60">
      <legend class="sr-only">{{ form.name }}</legend>
      <TextField
        v-model="title"
        :label="messages.submission.title"
        name="request-title"
        autocomplete="off"
        :hint="messages.submission.titleHint"
        :error="titleError"
      />
      <IntakeQuestionInputs v-model="answers" :questions="form.questions" :refused="refused" />
      <p v-if="form.attachments === 'required'" class="text-sm">
        {{ messages.submission.filesRequired }}
      </p>
      <div v-else-if="form.attachments === 'optional'" class="space-y-1">
        <div class="flex items-center gap-3">
          <Checkbox :id="filesId" v-model="hasFiles" :aria-describedby="`${filesId}-hint`" />
          <Label :for="filesId" class="touch-target font-normal">
            {{ messages.submission.addFiles }}
          </Label>
        </div>
        <p :id="`${filesId}-hint`" class="text-sm text-muted-foreground">
          {{ messages.submission.addFilesHint }}
        </p>
      </div>
    </fieldset>
    <Alert v-if="isUncertain && !isSubmitting">
      <CircleAlert aria-hidden="true" />
      <AlertDescription :id="uncertaintyId">
        {{ messages.submission.uncertain }}
      </AlertDescription>
    </Alert>
    <Alert v-else-if="problem" variant="destructive">
      <CircleAlert aria-hidden="true" />
      <AlertDescription>{{ problem }}</AlertDescription>
    </Alert>
    <Button
      type="submit"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="isSubmitting"
      :aria-describedby="isUncertain ? uncertaintyId : undefined"
    >
      {{ buttonText }}
    </Button>
  </form>
</template>
