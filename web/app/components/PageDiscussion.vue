<script setup lang="ts">
import { commentMessages } from "~/messages/comments";
import { pagePassageMessages } from "~/messages/pagePassages";

/**
 * The discussion of a page. A thread can be about a passage of the text, which stands beside it when there is
 * room. The two lead to each other through `usePagePassages()`.
 */
const props = defineProps<{
  workspaceId: string;
  workspaceSlug: string;
  page: { id: string; title: string };
  /** Whether the project is archived, so that nobody can write. */
  isArchived: boolean;
  /** Whether both can be seen at once now. */
  isBesideText: () => boolean;
}>();

const { $api } = useNuxtApp();
const route = useRoute();
const messages = useMessages(commentMessages);
const passageTexts = useMessages(pagePassageMessages);
const titleId = useId();
const list = useTemplateRef("list");
const linkedId = useLinkedCommentId();
const passages = usePagePassages();
const { draft, lostIds, activeId } = passages;
const pageId = props.page.id;

const drafts = useCommentDrafts();
const discussion = useDiscussion({
  workspaceId: props.workspaceId,
  requests: createPageComments($api, props.workspaceId, pageId),
  readRights: () => props.isArchived,
  isAbout(message) {
    switch (message.type) {
      case "page_comments":
      // What the user may do here comes with the page.
      case "pages":
        return message.changed.includes(pageId);
      case "refresh":
      // Something can have changed between the first answer and the first message.
      case "subscribed":
        return true;
      default:
        return false;
    }
  },
  // The text marks every open thread, and the filters are about all of them.
  isWhole: true,
  readLinkedId: () => linkedId.value,
  isNeeded: drafts.isNeeded,
});
const { linked } = discussion;

const attachments = usePageAttachments(
  props.workspaceId,
  pageId,
  () => discussion.canComment.value,
);
const subject: DiscussionSubject = {
  kind: "page",
  place: { pageId },
  attachments,
  reloadFiles: () => attachments.reload(),
  isReadOnly: () => props.isArchived,
  readMentionPlace: () => ({ workspaceId: props.workspaceId, pageId }),
  readReminderSource: () => ({ page: props.page }),
  readListId: () => undefined,
  async start(body) {
    const { value: selected } = draft;
    const passage = selected && (await (passages.takeDraft.value?.() ?? selected.anchor));
    await discussion.start({ body, passage });
    // Otherwise, the new thread would be out of sight.
    if (state.value === "resolved") state.value = "open";
    isPinned.value = false;
  },
  explainRefusal(refusal) {
    if (refusal instanceof PassageProblem) return passageTexts.value[refusal.reason];
    return rejectedFields(refusal).includes("passage") ? passageTexts.value.refused : undefined;
  },
};

/** How many threads appear at once. */
const THREADS_AT_ONCE = 20;
const state = ref<ThreadState>("open");
const isPinned = ref(false);
const shownCount = ref(THREADS_AT_ONCE);
watch([state, isPinned], () => {
  shownCount.value = THREADS_AT_ONCE;
});
const chosen = computed(() =>
  discussion.threads.value?.filter(
    (thread) =>
      isWriting(thread) || (isInState(thread, state.value) && (thread.isPinned || !isPinned.value)),
  ),
);
const shown = computed(() =>
  chosen.value?.filter((thread, index) => index < shownCount.value || isWriting(thread)),
);
const none = computed(() => {
  const isAnyThere = Boolean(discussion.threads.value?.length);
  if (!isAnyThere || state.value === "all") {
    return isAnyThere ? passageTexts.value.none.pinned : messages.value.none;
  }
  return passageTexts.value.none[isPinned.value ? "pinned" : state.value];
});

/** Whether the user is typing something there, which must not go out of sight. */
function isWriting({ comment, replies }: CommentThread): boolean {
  return [comment, ...replies.items].some(({ id }) => drafts.isNeeded(id));
}

async function showMore(): Promise<void> {
  shownCount.value += THREADS_AT_ONCE;
}

watchEffect(() => {
  passages.canComment.value = discussion.canComment.value;
});
watchEffect(() => {
  const threads = [...(linked.value ? [linked.value] : []), ...(discussion.threads.value ?? [])];
  passages.threads.value = threads.flatMap(({ passage, resolvedAt }) => {
    if (!passage?.place || (resolvedAt && passage.id !== activeId.value)) return [];
    const { start, end } = passage.place;
    return { id: passage.id, start, end };
  });
});
watch(
  () => linked.value?.passage?.id,
  (id) => {
    activeId.value = id;
  },
);
// Without the form, nothing is written about the selected text any more.
watch(
  () => drafts.find("new"),
  (open) => {
    if (!open) draft.value = undefined;
  },
);

const reading = createLiveReading(
  async (noteRequests) => {
    noteRequests(1);
    await discussion.reload();
    return discussion.failure.value === undefined;
  },
  () => 1,
);
watch(passages.outdated, () => reading.request());

/** The comment to which the user came from the text, where they stay. */
let openedFromText: string | undefined;

function showForm(): void {
  list.value?.openForm();
}

async function openThread(id: string): Promise<void> {
  openedFromText = id;
  if (linkedId.value === id) await list.value?.showLinked();
  else await navigateTo({ query: { ...route.query, comment: id, passage: undefined } });
}
defineExpose({ showForm, openThread });

/** A link leads to the comment and to its text, unless only one of them has room on the screen. */
function handleLinkShown(): void {
  const id = linked.value?.passage?.id;
  if (!id || linkedId.value === openedFromText || !props.isBesideText()) return;
  passages.request.value = { id, takesFocus: false };
}
</script>

<template>
  <section :aria-labelledby="titleId" class="space-y-4">
    <h2 :id="titleId" class="text-xl font-semibold">{{ messages.title }}</h2>
    <DiscussionThreads
      ref="list"
      :workspace-id="workspaceId"
      :workspace-slug="workspaceSlug"
      :subject="subject"
      :discussion="discussion"
      :drafts="drafts"
      :threads="shown"
      :none="none"
      :has-more="(chosen?.length ?? 0) > shownCount"
      :load-more="showMore"
      @link-shown="handleLinkShown"
    >
      <template #start>
        <PassageQuote v-if="draft" :quote="draft.quote" :label="passageTexts.about">
          <p v-if="lostIds.has(DRAFT_PASSAGE)" role="alert" class="text-xs text-destructive">
            {{ passageTexts.gone }}
          </p>
          <Button
            type="button"
            variant="link"
            size="sm"
            class="touch-target px-0"
            @click="draft = undefined"
          >
            {{ passageTexts.aboutPage }}
          </Button>
        </PassageQuote>
      </template>
      <template #filters>
        <DiscussionFilters
          v-if="discussion.threads.value?.length"
          v-model:state="state"
          v-model:pinned="isPinned"
        />
      </template>
    </DiscussionThreads>
  </section>
</template>
