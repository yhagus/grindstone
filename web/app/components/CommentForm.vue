<script setup lang="ts">
import { Paperclip } from "@lucide/vue";

import { commentMessages } from "~/messages/comments";

/**
 * Writes a comment, a reply or an edit, whose text is the draft at `place`. The files that the user chooses are
 * attached to the work item or page, and the text then refers to them. After a refusal, the text stays.
 */
const props = defineProps<{
  place: DraftPlace;
  label: string;
  /** The text of the button that sends. */
  submit: string;
  /** The names of the people and files in the text so far. */
  mentions?: readonly RichTextName[];
  references?: readonly RichTextName[];
  /** Why the text cannot be sent any more. */
  blocked?: string;
  /** Whether the slot asks what becomes of the text, with a button of its own that sends it. */
  isContested?: boolean;
  send: (body: string) => Promise<CommentOutcome>;
}>();
const emit = defineEmits<{ closed: [] }>();
defineSlots<{ default?(controls: { submit: () => Promise<void>; isSending: boolean }): unknown }>();

const messages = useMessages(commentMessages);
const { describeApiError } = useApiErrorMessages();
const { workspaceId, subject, drafts, openAttachment, announce } = useDiscussionContext();
const { files } = subject.attachments;
const field = useTemplateRef("field");
const fileInput = useTemplateRef("fileInput");
const reasonId = useId();

const body = computed({
  get: () => drafts.find(props.place)?.body ?? "",
  set: (text) => drafts.write(props.place, text),
});

const { uploads, remainingLimits, add, retry, cancel } = useAttachmentUploads(
  subject.attachments,
  () => subject.reloadFiles(),
  (file) => field.value?.insertAttachment(file),
);
const isUploading = computed(() => uploads.value.some(({ state }) => isUploadRunning(state)));

function handleFiles(): void {
  if (!fileInput.value) return;
  add([...(fileInput.value.files ?? [])]);
  // Otherwise the same file could not be chosen again.
  fileInput.value.value = "";
}

const isSending = ref(false);
const isEmptyRefused = ref(false);
const error = shallowRef<unknown>();
watch(body, () => {
  isEmptyRefused.value = false;
});

const fieldProblem = computed(() => {
  if (isEmptyRefused.value) return messages.value.write.empty;
  if (!rejectedFields(error.value).includes("body")) return undefined;
  const { refusedReference, refusedPageReference } = messages.value.write;
  return subject.kind === "page" ? refusedPageReference : refusedReference;
});
const problem = computed(() => {
  if (!error.value || props.blocked || fieldProblem.value) return undefined;
  // The slot says so, with what is saved now.
  if (isRefusal(error.value, "COMMENT_CHANGED") && props.isContested) return undefined;
  if (isRefusal(error.value, "AUTH_FORBIDDEN")) return messages.value.write.forbidden;
  return subject.explainRefusal?.(error.value) ?? describeApiError(error.value);
});

async function submitText(): Promise<void> {
  if (isSending.value || isUploading.value || props.blocked) return;
  error.value = undefined;
  isEmptyRefused.value = body.value.trim() === "";
  if (isEmptyRefused.value || countCharacters(body.value) > MOST_COMMENT_CHARACTERS) {
    return field.value?.focus();
  }
  const { activeElement: pressed } = document;
  isSending.value = true;
  try {
    const outcome = await props.send(body.value);
    drafts.close(props.place);
    void announce(outcome);
    emit("closed");
  } catch (refusal) {
    error.value = refusal;
  } finally {
    isSending.value = false;
  }
  // A refusal can take the button away that was pressed.
  await nextTick();
  if (error.value && !pressed?.isConnected) field.value?.focus();
}

function discard(): void {
  if (isSending.value) return;
  drafts.close(props.place);
  emit("closed");
}

defineExpose({ focus: () => field.value?.focus() });

/** The editor makes a line break of the same keys, so this comes first. */
function handleKeydown(event: KeyboardEvent): void {
  if (event.key !== "Enter" || !(event.ctrlKey || event.metaKey) || isComposing(event)) return;
  event.preventDefault();
  event.stopPropagation();
  if (!props.isContested) void submitText();
}
</script>

<template>
  <form
    class="space-y-2"
    :aria-label="label"
    novalidate
    @submit.prevent="submitText"
    @keydown.capture="handleKeydown"
  >
    <slot :submit="submitText" :is-sending="isSending" />
    <RichTextField
      ref="field"
      v-model="body"
      :label="label"
      name="body"
      surface="comment"
      :most-characters="MOST_COMMENT_CHARACTERS"
      :error="fieldProblem"
      is-label-hidden
      starts-focused
      :is-disabled="isSending"
      :mentions="mentions"
      :attachments="[...(references ?? []), ...(files ?? [])]"
      :mention-place="{ workspaceId, listId: subject.readListId() }"
      :files="files ?? []"
      :open-attachment="openAttachment"
    />
    <ul v-if="uploads.length > 0" class="divide-y border-y text-sm">
      <li v-for="upload in uploads" :key="upload.id">
        <WorkItemAttachmentUpload
          :upload="upload"
          @cancel="cancel(upload)"
          @retry="retry(upload)"
        />
      </li>
    </ul>
    <p v-if="blocked ?? problem" role="alert" class="text-sm text-destructive">
      {{ blocked ?? problem }}
    </p>
    <p v-if="isUploading" :id="reasonId" class="text-sm text-muted-foreground">
      {{ messages.write.isUploading }}
    </p>
    <div class="flex flex-wrap items-center gap-2">
      <Button
        v-if="!blocked && !isContested"
        type="submit"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSending || isUploading"
        :aria-describedby="isUploading ? reasonId : undefined"
        :title="nameModifiedPress('Enter').join('+')"
      >
        {{ submit }}
      </Button>
      <Button
        type="button"
        variant="outline"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSending"
        @click="discard"
      >
        {{ drafts.isEdited(place) ? messages.write.discard : messages.write.cancel }}
      </Button>
      <template v-if="remainingLimits && !blocked">
        <Button
          type="button"
          variant="ghost"
          class="touch-target aria-disabled:opacity-50 sm:ml-auto"
          :aria-disabled="isSending"
          @click="isSending || fileInput?.click()"
        >
          <Paperclip aria-hidden="true" />
          {{ messages.write.attach }}
        </Button>
        <input
          ref="fileInput"
          type="file"
          multiple
          hidden
          :accept="toAcceptedFiles(remainingLimits.allowedTypes)"
          @change="handleFiles"
        />
      </template>
    </div>
  </form>
</template>
