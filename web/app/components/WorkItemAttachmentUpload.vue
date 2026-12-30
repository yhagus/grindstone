<script setup lang="ts">
import { attachmentMessages } from "~/messages/attachments";

/** A file on its way to the open work item: how far it is, or why it is not attached. */
const props = defineProps<{
  upload: AttachmentUpload;
  /** Replaces the text for a file that waits, where that is not for other uploads. */
  waitingText?: string;
  cancelLabel?: string;
  /** Whether the user can neither cancel the upload nor try it again now. */
  isFixed?: boolean;
  /** Explains a failure first. Without an answer, the general text stands. */
  explain?: (error: unknown) => string | undefined;
}>();
const emit = defineEmits<{ cancel: []; retry: [] }>();

const messages = useMessages(attachmentMessages);
const { formatSize, formatShare } = useFileSizes();
const { describeUploadFailure } = useAttachmentErrors();

const name = computed(() => props.upload.file.name);
/** Like the share that is said, in whole percent. `undefined` before anything is sent. */
const percent = computed(() => {
  const { state } = props.upload;
  if (state.step === "sending") return Math.floor(state.sentShare * 100);
  return state.step === "confirming" ? 100 : undefined;
});
const progress = computed(() => {
  const { state, file } = props.upload;
  const { steps } = messages.value.upload;
  switch (state.step) {
    case "sending":
      return steps.sending(formatShare((percent.value ?? 0) / 100), formatSize(file.size));
    case "waiting":
      return props.waitingText ?? steps.waiting;
    case "confirming":
    case "cancelling":
      return steps[state.step];
    default:
      return undefined;
  }
});
const cancelText = computed(() => {
  const { dismiss, cancel } = messages.value.upload;
  return props.cancelLabel ?? (problem.value ? dismiss : cancel);
});
const problem = computed(() => {
  const {
    state,
    progress: { reached },
  } = props.upload;
  if (state.step === "refused") return describeRefusal(state.refusal);
  if (state.step !== "failed") return undefined;
  if (reached === "confirmation") return messages.value.failed.outcomeUnknown;
  return props.explain?.(state.reason) ?? describeUploadFailure(state.reason);
});

function describeRefusal(refusal: FileRefusal): string {
  const { refused } = messages.value;
  if ("limit" in refusal) return refused[refusal.kind](formatSize(refusal.limit));
  return refused[refusal.kind];
}
</script>

<template>
  <div class="space-y-2 py-2">
    <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-1">
      <div class="min-w-0 flex-1 basis-32 space-y-1">
        <p class="font-medium wrap-anywhere">{{ name }}</p>
        <p v-if="progress" class="text-muted-foreground tabular-nums">{{ progress }}</p>
      </div>
      <div v-if="!isFixed" class="flex flex-wrap gap-2">
        <Button
          v-if="upload.state.step === 'failed'"
          type="button"
          variant="outline"
          size="sm"
          class="touch-target"
          :aria-label="`${messages.upload.retry}: ${name}`"
          @click="emit('retry')"
        >
          {{ messages.upload.retry }}
        </Button>
        <Button
          type="button"
          variant="outline"
          size="sm"
          class="touch-target aria-disabled:opacity-50"
          :aria-label="`${cancelText}: ${name}`"
          :aria-disabled="upload.state.step === 'cancelling'"
          @click="emit('cancel')"
        >
          {{ cancelText }}
        </Button>
      </div>
    </div>
    <div
      v-if="percent !== undefined"
      role="progressbar"
      :aria-label="messages.upload.progress(name)"
      aria-valuemin="0"
      aria-valuemax="100"
      :aria-valuenow="percent"
      class="h-1 overflow-hidden rounded-full bg-secondary"
    >
      <div class="h-full bg-primary transition-[width]" :style="{ width: `${percent}%` }" />
    </div>
    <p v-if="problem" role="alert" class="text-destructive">{{ problem }}</p>
  </div>
</template>
