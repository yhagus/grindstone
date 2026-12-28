<script setup lang="ts">
import { MessageSquarePlus } from "@lucide/vue";

import type { components } from "~/generated/api";
import { commentMessages } from "~/messages/comments";

/**
 * The discussion of the open work item. `?comment=<ID>` in the address leads to one comment: its thread then
 * stands above the others, whichever page of them it is on.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  openItem: OpenWorkItem;
  item: WorkItem;
}>();

const route = useRoute();
const router = useRouter();
const messages = useMessages(commentMessages);
const { describeApiError } = useApiErrorMessages();
const section = useTemplateRef("section");
const frame = useTemplateRef("frame");
const startButton = useTemplateRef("startButton");

const linkedId = computed(() => {
  const { comment } = route.query;
  return typeof comment === "string" && comment ? comment : undefined;
});

const drafts = useCommentDrafts();
const readItem = (): WorkItem => props.item;
const discussion = useDiscussion({
  workspaceId: props.workspace.id,
  readItem,
  readLinkedId: () => linkedId.value,
  isNeeded: drafts.isNeeded,
});
const { threads, linked, isLinkBroken, failure, canComment, hasMore, loadMore, reload } =
  discussion;
const attachments = useWorkItemAttachments(props.workspace.id, props.openItem, props.item.id);
const { openAttachment, problem: downloadProblem } = useReferencedFiles(attachments);

const outcome = shallowRef<CommentOutcome>();
const refusal = shallowRef<unknown>();
const problem = computed(() => {
  if (!refusal.value) return downloadProblem.value;
  if (isRefusal(refusal.value, "NOT_FOUND")) return messages.value.actionGone;
  return describeApiError(refusal.value);
});

function announce(result: CommentOutcome | undefined): void {
  outcome.value = result;
  refusal.value = undefined;
}

async function perform(
  change: () => Promise<CommentOutcome | undefined>,
  place: HTMLElement | null,
): Promise<void> {
  announce(undefined);
  try {
    announce(await change());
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
  workspaceId: props.workspace.id,
  workspaceSlug: props.workspace.slug,
  openItem: props.openItem,
  readItem,
  discussion,
  drafts,
  attachments,
  openAttachment,
  linkedId,
  announce,
  perform,
});

// A thread that gets another place, such as a pinned one, would lose the focus with it.
watch([threads, linked], async () => {
  const { activeElement } = document;
  if (!(activeElement instanceof HTMLElement) || !frame.value?.contains(activeElement)) return;
  await nextTick();
  if (document.activeElement !== document.body) return;
  (activeElement.isConnected ? activeElement : frame.value)?.focus({ preventScroll: true });
});

/** The linked comment that the page already led to, so that no later answer does it again. */
let shownLink: string | undefined;
watch(linked, async (thread) => {
  const { value: id } = linkedId;
  if (!thread || !id || id === shownLink) return;
  shownLink = id;
  await section.value?.reveal();
  const comment = frame.value?.querySelector<HTMLElement>(`[data-comment-id="${CSS.escape(id)}"]`);
  comment?.focus({ preventScroll: true });
  comment?.scrollIntoView({ block: "center" });
});
watch(linkedId, (id) => {
  if (!id) shownLink = undefined;
});

async function closeLink(): Promise<void> {
  await router.replace({ query: { ...route.query, comment: undefined } });
  frame.value?.focus({ preventScroll: true });
}

const isStarting = computed(
  () => drafts.find("new") !== undefined && (canComment.value || drafts.isEdited("new")),
);
const readOnlyReason = computed(() => {
  if (canComment.value || !threads.value) return undefined;
  const { archived, forbidden } = messages.value.readOnly;
  return props.openItem.isReadOnly.value ? archived : forbidden;
});

async function send(body: string): Promise<CommentOutcome> {
  await discussion.start(body);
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
      await loadMore();
      return undefined;
    }, null);
  } finally {
    isLoadingMore.value = false;
  }
}
</script>

<template>
  <WorkItemSection
    ref="section"
    :workspace-id="workspace.id"
    name="discussion"
    :title="messages.title"
  >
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
        place="new"
        :label="messages.write.comment"
        :submit="messages.write.send"
        :blocked="canComment ? undefined : (readOnlyReason ?? messages.write.forbidden)"
        :send="send"
        @closed="handleClosed"
      />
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

      <LoadFailure v-if="failure" :error="failure" @retry="reload" />
      <p v-else-if="!threads" role="status" class="text-muted-foreground">{{ messages.loading }}</p>
      <template v-else>
        <div v-if="linked" class="space-y-3 border-y py-4">
          <DiscussionThread :key="linked.comment.id" :thread="linked" />
          <Button type="button" variant="outline" size="sm" class="touch-target" @click="closeLink">
            {{ messages.link.close }}
          </Button>
        </div>
        <p v-else-if="threads.length === 0" class="text-muted-foreground">{{ messages.none }}</p>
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
  </WorkItemSection>
</template>
