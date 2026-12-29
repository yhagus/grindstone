<script setup lang="ts">
import { MessageSquarePlus } from "@lucide/vue";

import { commentMessages } from "~/messages/comments";

/**
 * The threads of a work item or page and the form for another one. `?comment=<ID>` in the address leads to one
 * comment: its thread then stands above the others, whichever page of them it is on.
 */
const props = defineProps<{
  workspaceId: string;
  workspaceSlug: string;
  subject: DiscussionSubject;
  discussion: Discussion;
  drafts: CommentDrafts;
  /** Those to list below the one that the address leads to. `undefined` until they are loaded. */
  threads: readonly CommentThread[] | undefined;
  /** What to say when there are none. */
  none: string;
  hasMore: boolean;
  loadMore: () => Promise<void>;
  /** Shows this component before it leads to a comment. */
  reveal?: () => Promise<void>;
}>();
/** The comment that the address names has the focus and is in sight now. */
const emit = defineEmits<{ linkShown: [] }>();
defineSlots<{
  /** Stands in the form for a new thread. */
  start?(): unknown;
  /** Stands above the threads. */
  filters?(): unknown;
}>();

const route = useRoute();
const router = useRouter();
const messages = useMessages(commentMessages);
const { describeApiError } = useApiErrorMessages();
const frame = useTemplateRef("frame");
const startButton = useTemplateRef("startButton");
const startForm = useTemplateRef("startForm");

const linkedId = useLinkedCommentId();
const { linked, isLinkBroken, failure, canComment, reload } = props.discussion;
const { openAttachment, problem: downloadProblem } = useReferencedFiles(props.subject.attachments);

const outcome = shallowRef<CommentOutcome>();
const refusal = shallowRef<unknown>();
const problem = computed(() => {
  if (!refusal.value) return downloadProblem.value;
  if (isRefusal(refusal.value, "NOT_FOUND")) return messages.value.actionGone;
  return describeApiError(refusal.value);
});

/** Reads the outcome out, also when it is the same as before. */
async function announce(result: CommentOutcome): Promise<void> {
  clearOutcome();
  await nextTick();
  outcome.value = result;
}

function clearOutcome(): void {
  outcome.value = undefined;
  refusal.value = undefined;
}

async function perform(
  change: () => Promise<CommentOutcome | undefined>,
  place: HTMLElement | null,
): Promise<void> {
  clearOutcome();
  try {
    const result = await change();
    if (result) await announce(result);
  } catch (error) {
    await nextTick();
    if (place?.isConnected) throw error;
    refusal.value = error;
  } finally {
    await nextTick();
    if (document.activeElement === document.body) {
      (place?.isConnected ? place : frame.value)?.focus({ preventScroll: true });
    }
  }
}

provideDiscussionContext({
  workspaceId: props.workspaceId,
  workspaceSlug: props.workspaceSlug,
  subject: props.subject,
  discussion: props.discussion,
  drafts: props.drafts,
  openAttachment,
  linkedId,
  announce,
  perform,
});

// A thread that gets another place, such as a pinned one, would lose the focus with it.
useKeptFocus(frame, () => [props.threads, linked.value]);

/** The linked comment that the page already led to, so that no later answer does it again. */
let shownLink: string | undefined;
watch(linked, async (thread) => {
  const { value: id } = linkedId;
  if (!thread || !id || id === shownLink) return;
  shownLink = id;
  await showLinked();
});

/** Leads to the comment that the address names, also again. */
async function showLinked(): Promise<void> {
  const { value: id } = linkedId;
  if (!id) return;
  await props.reveal?.();
  const comment = frame.value?.querySelector<HTMLElement>(`[data-comment-id="${CSS.escape(id)}"]`);
  comment?.focus({ preventScroll: true });
  comment?.scrollIntoView({ block: "center" });
  emit("linkShown");
}
watch(linkedId, (id) => {
  if (!id) shownLink = undefined;
});

async function closeLink(): Promise<void> {
  const refused = await router.replace({ query: { ...route.query, comment: undefined } });
  // The user stays because of a file that is on its way.
  if (refused) return;
  frame.value?.focus({ preventScroll: true });
}

const isStarting = computed(
  () =>
    props.drafts.find("new") !== undefined && (canComment.value || props.drafts.isEdited("new")),
);
const readOnlyReason = computed(() => {
  if (canComment.value || !props.threads) return undefined;
  const { archived, archivedPage, forbidden } = messages.value.readOnly;
  if (!props.subject.isReadOnly()) return forbidden;
  return props.subject.kind === "page" ? archivedPage : archived;
});

/** Opens the form for a new thread, or goes on in it. */
function openForm(): void {
  if (startForm.value) startForm.value.focus();
  else props.drafts.open("new");
}
defineExpose({ openForm, showLinked });

async function send(body: string): Promise<CommentOutcome> {
  await props.subject.start(body);
  return "commented";
}

async function handleClosed(): Promise<void> {
  await nextTick();
  startButton.value?.querySelector("button")?.focus({ preventScroll: true });
}

const isLoadingMore = ref(false);
async function showMore(): Promise<void> {
  if (isLoadingMore.value) return;
  isLoadingMore.value = true;
  try {
    await perform(async () => {
      await props.loadMore();
      return undefined;
    }, null);
  } finally {
    isLoadingMore.value = false;
  }
}
</script>

<template>
  <div
    ref="frame"
    role="group"
    :aria-label="messages.title"
    tabindex="-1"
    class="space-y-4 text-sm outline-none"
  >
    <p v-if="readOnlyReason" class="text-muted-foreground">{{ readOnlyReason }}</p>
    <CommentForm
      v-if="isStarting"
      ref="startForm"
      place="new"
      :label="messages.write.comment"
      :submit="messages.write.send"
      :blocked="canComment ? undefined : (readOnlyReason ?? messages.write.forbidden)"
      :send="send"
      @closed="handleClosed"
    >
      <slot name="start" />
    </CommentForm>
    <span v-else-if="canComment" ref="startButton" class="inline-flex">
      <Button type="button" variant="outline" class="touch-target" @click="drafts.open('new')">
        <MessageSquarePlus aria-hidden="true" />
        {{ messages.write.start }}
      </Button>
    </span>
    <p v-if="isLinkBroken" role="status" class="text-muted-foreground">
      {{ messages.link.broken }}
    </p>
    <p role="status" class="sr-only">{{ outcome && messages.outcome[outcome] }}</p>
    <p v-if="problem" role="alert" class="text-destructive">{{ problem }}</p>

    <slot name="filters" />
    <LoadFailure v-if="failure" :error="failure" @retry="reload" />
    <p v-else-if="!threads" role="status" class="text-muted-foreground">{{ messages.loading }}</p>
    <template v-else>
      <LinkedDiscussionThread v-if="linked" :thread="linked" @close="closeLink" />
      <p v-else-if="threads.length === 0" class="text-muted-foreground">{{ none }}</p>
      <ul v-if="threads.length > 0" :aria-label="messages.title" class="divide-y border-y">
        <li v-for="thread in threads" :key="thread.comment.id" class="py-4">
          <DiscussionThread :thread="thread" />
        </li>
      </ul>
      <Button
        v-if="hasMore"
        type="button"
        variant="outline"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="isLoadingMore"
        @click="showMore"
      >
        {{ messages.more }}
      </Button>
    </template>
  </div>
</template>
