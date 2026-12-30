<script setup lang="ts">
import { CircleAlert } from "@lucide/vue";

import { attachmentMessages } from "~/messages/attachments";
import { intakeMessages } from "~/messages/intake";

/**
 * The files of an intake request. While it waits for them, its author adds them here and then hands the
 * request over. Afterwards they stay as they are.
 */
const props = defineProps<{
  workspaceId: string;
  request: IntakeRequest;
  reload: () => Promise<void>;
  submit: () => Promise<void>;
}>();
const emit = defineEmits<{ submitted: [] }>();

const messages = useMessages(intakeMessages);
const attachmentTexts = useMessages(attachmentMessages);
const { describeApiError } = useApiErrorMessages();
const { describeIntakeRefusal } = useIntakeRefusals();
const titleId = useId();

const isSubmitted = computed(() => props.request.submittedAt !== undefined);
const attachments = useIntakeRequestAttachments(
  props.workspaceId,
  props.request.id,
  () => isSubmitted.value,
);
/** How many chosen files are not attached. They would not come along. */
const waitingCount = ref(0);
const isBlocked = ref(false);
watch(waitingCount, () => {
  isBlocked.value = false;
});

const {
  isSubmitting,
  error,
  submit: handOver,
} = useFormSubmission(async () => {
  isBlocked.value = waitingCount.value > 0;
  if (isBlocked.value) return;
  await props.submit();
  emit("submitted");
});
const problem = computed(() => {
  if (isBlocked.value) return messages.value.files.unfinished;
  if (!error.value) return undefined;
  return describeIntakeRefusal(error.value) ?? describeApiError(error.value);
});
</script>

<template>
  <section :aria-labelledby="titleId" class="max-w-3xl space-y-4">
    <h2 :id="titleId" class="text-xl font-semibold">{{ attachmentTexts.title }}</h2>
    <AttachmentPanel
      :attachments="attachments"
      :reload-owner="reload"
      :unnamed-person="request.isAnonymous ? messages.anonymous : undefined"
      @waiting="waitingCount = $event"
    />
    <form v-if="!isSubmitted" class="space-y-4" novalidate @submit.prevent="handOver">
      <p class="text-sm text-muted-foreground">{{ messages.files.final }}</p>
      <Alert v-if="problem" variant="destructive">
        <CircleAlert aria-hidden="true" />
        <AlertDescription>{{ problem }}</AlertDescription>
      </Alert>
      <Button
        type="submit"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting"
      >
        {{ isSubmitting ? messages.submission.submitting : messages.submission.submit }}
      </Button>
    </form>
  </section>
</template>
