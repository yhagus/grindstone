<script setup lang="ts">
import { triageMessages } from "~/messages/triage";
import { workItemMessages } from "~/messages/workItems";

/**
 * What the reviewers and the author of an intake request write to each other. While the request needs information,
 * the message of its author is the answer. `reload` reads the request again, whose status that changes.
 */
const props = defineProps<{
  workspaceId: string;
  request: IntakeRequest;
  isAuthor: boolean;
  reload: () => Promise<void>;
}>();

const messages = useMessages(triageMessages);
const itemTexts = useMessages(workItemMessages);
const { describeApiError } = useApiErrorMessages();
const { formatDateTime } = useDates();
const titleId = useId();
const frame = useTemplateRef("frame");
const {
  messages: entries,
  failure,
  reload: reloadMessages,
  send,
} = useIntakeDiscussion(props.workspaceId, props.request.id);

const body = ref("");
const hasInput = computed(() => body.value.trim() !== "");
reportUnsavedEdits(hasInput);
/** The text that was refused. The mark goes with the next letter. */
const refusedBody = ref<string>();
const isSent = ref(false);
watch(body, (typed) => {
  if (typed) isSent.value = false;
});

const isAnswer = computed(
  () => props.isAuthor && props.request.status.kind === "needs_information",
);
const hint = computed(() => {
  const { authorHint, anonymousHint, reviewerHint } = messages.value.discussion;
  if (props.isAuthor) return authorHint;
  return props.request.isAnonymous ? anonymousHint : reviewerHint;
});
const isTooLong = computed(() => countCharacters(body.value) > MOST_INTAKE_MESSAGE_CHARACTERS);
const bodyError = computed(() => {
  if (isTooLong.value) return messages.value.decision.tooLong;
  return refusedBody.value === body.value ? messages.value.discussion.missing : undefined;
});

const { isSubmitting, error, submit } = useFormSubmission(async () => {
  isSent.value = false;
  if (!hasInput.value || isTooLong.value) {
    refusedBody.value = body.value;
    return;
  }
  const sent = body.value;
  try {
    await send(sent.trim());
  } catch (refusal) {
    // The user may no longer write here.
    if (isVerdict(refusal)) await props.reload();
    throw refusal;
  }
  // The user may have typed on while the message was on its way.
  if (body.value === sent) body.value = "";
  isSent.value = true;
  await props.reload();
});

async function handleSubmit(event: Event): Promise<void> {
  await submit(event);
  await nextTick();
  frame.value?.querySelector("textarea")?.focus();
}

function nameAuthor({ author }: IntakeMessage): string {
  return author?.name ?? itemTexts.value.details.deletedUser;
}
</script>

<template>
  <section ref="frame" :aria-labelledby="titleId" class="max-w-3xl space-y-4">
    <h2 :id="titleId" class="text-xl font-semibold">{{ messages.discussion.title }}</h2>
    <LoadFailure v-if="failure" :error="failure" @retry="reloadMessages" />
    <p v-else-if="!entries" role="status" class="text-sm text-muted-foreground">
      {{ messages.discussion.loading }}
    </p>
    <!-- A new message of somebody else is read out. -->
    <div v-else role="log" :aria-labelledby="titleId">
      <p v-if="entries.length === 0" class="text-sm text-muted-foreground">
        {{ messages.discussion.none }}
      </p>
      <ol v-else class="divide-y border-y text-sm">
        <li v-for="entry in entries" :key="entry.id" class="space-y-1 py-3">
          <p class="flex flex-wrap items-baseline gap-x-2">
            <span class="font-medium wrap-anywhere">{{ nameAuthor(entry) }}</span>
            <span v-if="entry.isQuestion" class="text-xs font-medium">
              {{ messages.discussion.question }}
            </span>
            <time :datetime="entry.createdAt" class="text-xs text-muted-foreground">
              {{ formatDateTime(entry.createdAt) }}
            </time>
          </p>
          <p class="leading-normal wrap-anywhere whitespace-pre-line">{{ entry.body }}</p>
        </li>
      </ol>
    </div>

    <form
      v-if="request.canReply"
      class="max-w-xl space-y-3"
      novalidate
      @submit.prevent="handleSubmit"
    >
      <p v-if="isAnswer" class="text-sm font-medium">{{ messages.discussion.asksYou }}</p>
      <p v-if="error" role="alert" class="text-sm text-destructive">
        {{ describeApiError(error) }}
      </p>
      <TextAreaField
        v-model="body"
        name="message"
        :label="isAnswer ? messages.discussion.answer : messages.discussion.ownMessage"
        :hint="hint"
        :error="bodyError"
      />
      <Button
        type="submit"
        :variant="isAnswer ? 'default' : 'outline'"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isSubmitting"
      >
        <template v-if="isSubmitting">{{ messages.discussion.sending }}</template>
        <template v-else>
          {{ isAnswer ? messages.discussion.sendAnswer : messages.discussion.send }}
        </template>
      </Button>
    </form>
    <LostInput
      v-else-if="hasInput"
      :detail="messages.discussion.lost"
      :input="body"
      :discard-label="messages.discussion.discard"
      @discard="body = ''"
    />
    <p v-else class="text-sm text-muted-foreground">{{ messages.discussion.readOnly }}</p>
    <p role="status" :class="isSent ? 'text-sm' : 'sr-only'">
      {{ isSent ? messages.discussion.sent : "" }}
    </p>
  </section>
</template>
