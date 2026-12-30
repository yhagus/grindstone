<script setup lang="ts">
import { getSchema } from "@tiptap/core";
import type { Extension } from "@tiptap/core";
import type { Node } from "@tiptap/pm/model";
import { Editor, EditorContent } from "@tiptap/vue-3";

import { pageContentMessages } from "~/messages/pageContent";
import { listPageExtensions } from "~/utils/pageExtensions";
import { PageHighlighting } from "~/utils/pageHighlighting";
import { listDrawnPageExtensions } from "~/utils/pageNodeViews";

/**
 * Shows a text of a page that nobody can edit here, such as an earlier one, as the page itself does. It
 * belongs to one text, so give it another `key` for another one.
 */
const props = defineProps<{
  /** The document as the API has it. */
  content: Record<string, unknown>;
  /** What the API says about everything that the text refers to, for this reader. */
  references: readonly PageReference[];
  /** Where the text gets the files that it shows. */
  files: Pick<OwnerAttachments, "requestLink" | "download">;
  /** The workspace whose pages and work items the references lead to. Not needed when none of them is available. */
  workspaceSlug?: string;
  /** The name of the text for assistive technology. */
  label: string;
  /** What to say when there is no text. */
  empty: string;
  /** Whether the text is what the whole page is about, so that nothing has to set it apart. */
  isWholePage?: boolean;
  /** What to show in the text besides its content. */
  marks?: Extension;
}>();

const contentTexts = useMessages(pageContentMessages);

/** Without it, a later version of the application wrote something that this one does not know. */
const text = readText();
function readText(): Node | undefined {
  try {
    return getSchema(listPageExtensions()).nodeFromJSON(props.content);
  } catch {
    return undefined;
  }
}

const references = computed(
  () => new Map(props.references.map((reference) => [toReferenceKey(reference), reference])),
);
function findReference(reference: Pick<PageReference, "kind" | "id">): PageReference {
  return references.value.get(toReferenceKey(reference)) ?? { ...reference, available: false };
}
providePageResources({
  workspaceSlug: props.workspaceSlug,
  canEdit: computed(() => false),
  findReference,
  requestLink: (id) => props.files.requestLink(id),
  download: (id) => props.files.download(id),
});

const editor = text && createEditor();
function createEditor(): Editor {
  return new Editor({
    extensions: [
      ...listDrawnPageExtensions(
        {
          describeTask: (task) => task || contentTexts.value.emptyTask,
          describeToggle: (isOpen) => contentTexts.value.section[isOpen ? "close" : "open"],
        },
        describeNode,
      ),
      ...(props.marks ? [props.marks] : [PageHighlighting]),
    ],
    content: props.content,
    editable: false,
    editorProps: {
      attributes: () => ({
        // Nothing can be typed, so a screen reader reads it like the rest of the page.
        role: "document",
        "aria-label": props.label,
        class: props.isWholePage ? "rich-text" : "rich-text px-3 py-4",
      }),
    },
  });
}

/** What a reference is called now, in a text that the user copies. */
function describeNode(node: Node): string {
  const reference = readReference(node);
  return describePageReference(
    reference && findReference(reference),
    contentTexts.value.references,
  );
}

const isEmpty = text?.children.every(
  ({ type, childCount }) => type.name === "paragraph" && childCount === 0,
);
onBeforeUnmount(() => editor?.destroy());
</script>

<template>
  <PageOutdatedNotice v-if="!editor" />
  <p v-else-if="isEmpty" class="text-muted-foreground">{{ empty }}</p>
  <div v-else :class="{ 'rounded-md border border-input bg-background text-sm': !isWholePage }">
    <EditorContent :editor="editor" />
  </div>
</template>
