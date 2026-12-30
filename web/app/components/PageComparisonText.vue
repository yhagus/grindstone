<script setup lang="ts">
import { getSchema } from "@tiptap/core";

import { pageVersionMessages } from "~/messages/pageVersions";
import { CHANGE_LABEL, createPageChangeMarks } from "~/utils/pageChangeMarks";
import { mergeComparison } from "~/utils/pageComparison";
import type { MergedComparison } from "~/utils/pageComparison";
import { listPageExtensions } from "~/utils/pageExtensions";

/**
 * Shows both states of a page as one text, with what was added, removed and changed, and leads from one change
 * to the next. It belongs to one comparison in one language, so give it another `key` for another one.
 */
const props = defineProps<{
  blocks: PageComparison["blocks"];
  /** What the API says about everything that either state refers to, for this reader. */
  references: PageComparison["references"];
  workspaceId: string;
  workspaceSlug: string;
  pageId: string;
}>();

const messages = useMessages(pageVersionMessages);
const files = usePageAttachments(props.workspaceId, props.pageId, () => false);
const describeChange = usePageChangeTexts();
const frame = useTemplateRef<HTMLElement>("frame");

/** Without it, a later version of the application wrote something that this one does not know. */
const merged = merge();
function merge(): MergedComparison | undefined {
  try {
    return mergeComparison(props.blocks, getSchema(listPageExtensions()));
  } catch {
    return undefined;
  }
}
const marks = createPageChangeMarks(merged?.changes ?? [], describeChange);

const blockChanges = (merged?.changes ?? []).filter(({ isText }) => !isText);
const countChanges = (kind: string): number =>
  blockChanges.filter(({ change }) => change === kind).length;
const counts = computed(() =>
  messages.value.comparison.counts(
    countChanges("added"),
    countChanges("removed"),
    countChanges("changed"),
  ),
);

/** The number of the change that the user went to last, from 1. */
const position = ref(0);
function goBy(step: 1 | -1): void {
  const labels = frame.value?.querySelectorAll<HTMLElement>(`[${CHANGE_LABEL}]`);
  const next = position.value + step;
  const label = labels?.[next - 1];
  if (!label) return;
  position.value = next;
  label.focus({ preventScroll: true });
  label.scrollIntoView({ block: "center" });
}
</script>

<template>
  <PageOutdatedNotice v-if="!merged" />
  <div v-else class="space-y-3">
    <div
      v-if="blockChanges.length > 0"
      class="sticky top-(--bar-height) z-5 flex flex-wrap items-center gap-x-3 gap-y-2 bg-background py-2 text-sm"
    >
      <Button
        type="button"
        variant="outline"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="position <= 1"
        @click="goBy(-1)"
      >
        {{ messages.comparison.previous }}
      </Button>
      <Button
        type="button"
        variant="outline"
        class="touch-target aria-disabled:opacity-50"
        :aria-disabled="position >= blockChanges.length"
        @click="goBy(1)"
      >
        {{ messages.comparison.next }}
      </Button>
      <p>
        {{ position > 0 ? messages.comparison.position(position, blockChanges.length) : counts }}
      </p>
    </div>
    <p v-if="blockChanges.length > 0" class="text-sm text-muted-foreground">
      {{ messages.comparison.hint }}
    </p>
    <div ref="frame">
      <PageReading
        :content="merged.doc.toJSON()"
        :references="references"
        :files="files"
        :workspace-slug="workspaceSlug"
        :label="messages.comparison.field"
        :empty="messages.comparison.empty"
        :marks="marks"
      />
    </div>
  </div>
</template>
