<script setup lang="ts">
import { pagePassageMessages } from "~/messages/pagePassages";

/**
 * The text of a page with its discussion: beside it when there is room, and otherwise below. `?comment=<ID>` in the
 * address leads to a comment, and `?passage=<ID>` to a passage of the text.
 */
const props = defineProps<{
  workspaceId: string;
  workspaceSlug: string;
  page: { id: string; title: string };
  /** Whether the project is archived. */
  isArchived: boolean;
}>();

const messages = useMessages(pagePassageMessages);
const text = useTemplateRef("text");
const panel = useTemplateRef("panel");
const discussion = useTemplateRef("discussion");
const isCommentEdited = collectUnsavedEdits();

const { linked, lostIds, outdated, request } = providePagePassages({
  showForm: () => discussion.value?.showForm(),
  openThread: (id) => void discussion.value?.openThread(id),
});

const { passage, isGone } = useLinkedPassage(props.workspaceId, props.page.id, outdated);
watch(passage, (current, former) => {
  const { id, place } = current ?? {};
  linked.value = id && place ? { id, start: place.start, end: place.end } : undefined;
  if (id && id !== former?.id) request.value = { id, takesFocus: true };
});
const isPassageLost = computed(
  () =>
    passage.value !== undefined && (!passage.value.place || lostIds.value.has(passage.value.id)),
);

function isBesideText(): boolean {
  if (!text.value || !panel.value) return false;
  return panel.value.getBoundingClientRect().left >= text.value.getBoundingClientRect().right;
}
</script>

<template>
  <div class="@container">
    <div class="grid gap-8 @4xl:grid-cols-[minmax(0,1fr)_22rem]">
      <div ref="text" class="min-w-0 space-y-4">
        <div role="status" class="text-sm empty:hidden">
          <p v-if="isGone">{{ messages.link.gone }}</p>
          <template v-else-if="passage && isPassageLost">
            <p>{{ messages.link.lost }}</p>
            <PassageQuote class="mt-2" :quote="passage.quote" :label="messages.selection" />
          </template>
        </div>
        <LazyPageText
          :workspace-id="workspaceId"
          :workspace-slug="workspaceSlug"
          :page-id="page.id"
        />
      </div>
      <!-- Beside the text, it stays in sight and scrolls by itself. -->
      <div
        ref="panel"
        class="min-w-0 @4xl:sticky @4xl:top-[calc(var(--bar-height)+0.5rem)] @4xl:max-h-[calc(100dvh-var(--bar-height)-1rem)] @4xl:self-start @4xl:overflow-y-auto @4xl:border-l @4xl:py-1 @4xl:pr-1 @4xl:pl-4"
      >
        <PageDiscussion
          ref="discussion"
          :workspace-id="workspaceId"
          :workspace-slug="workspaceSlug"
          :page="page"
          :is-archived="isArchived"
          :is-beside-text="isBesideText"
        />
      </div>
    </div>
    <LeaveConfirmation :is-edited="isCommentEdited" :detail="messages.leave" />
  </div>
</template>
