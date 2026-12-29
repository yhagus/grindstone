<script setup lang="ts">
import { getSchema } from "@tiptap/core";
import { Collaboration } from "@tiptap/extension-collaboration";
import { CollaborationCaret } from "@tiptap/extension-collaboration-caret";
import { Editor, EditorContent } from "@tiptap/vue-3";
import type { Transaction } from "yjs";

import { pageTextMessages } from "~/messages/pageText";
import { hasUnknownContent, listPageExtensions, PAGE_FIELD } from "~/utils/pageExtensions";
import type { PageDocument } from "~/utils/pageSession";

/**
 * Edits the text of a page together with others. It belongs to one document, so give it the ID of that as
 * `key`, and only one whose content this version of the application knows.
 */
const props = defineProps<{ document: PageDocument; canEdit: boolean }>();
/** Something arrived that this version does not know. The editor has ended, before it could delete that. */
const emit = defineEmits<{ outdated: [] }>();

const messages = useMessages(pageTextMessages);
const { doc, awareness } = props.document;
const extensions = listPageExtensions();
const schema = getSchema(extensions);

const editor = new Editor({
  extensions: [
    ...extensions,
    Collaboration.configure({ document: doc, field: PAGE_FIELD }),
    CollaborationCaret.configure({
      provider: { awareness },
      // The API tells the others who this is.
      user: {},
      render: showCursor,
      selectionRender: ({ color }) => ({ class: "page-selection", style: `--person: ${color}` }),
    }),
  ],
  editable: props.canEdit,
  editorProps: { attributes: () => describeField() },
});
const { linkForm, toggleLinkForm, closeLinkForm, applyLink, removeLink } = useRichTextLinks(editor);

function showCursor({ name, color }: Record<string, unknown>): HTMLElement {
  const cursor = window.document.createElement("span");
  cursor.className = "page-cursor";
  cursor.style.setProperty("--person", String(color));
  // The list of participants has the names for assistive technology, which would read this in the sentence.
  cursor.setAttribute("aria-hidden", "true");
  const label = window.document.createElement("span");
  label.className = "page-cursor-name";
  label.textContent = String(name);
  cursor.append(label);
  return cursor;
}

function describeField(): Record<string, string> {
  return {
    role: "textbox",
    "aria-multiline": "true",
    "aria-label": messages.value.field,
    "aria-readonly": String(!props.canEdit),
    ...(props.canEdit ? { "aria-placeholder": messages.value.placeholder } : { tabindex: "0" }),
    // The name of a cursor in the first line has room above it.
    class: "rich-text min-h-64 px-3 py-6",
  };
}

watch(
  () => props.canEdit,
  (canEdit) => editor.setEditable(canEdit, false),
);
// The editor asks for its attributes again only when something changes in it.
watch(messages, () => {
  if (!editor.isDestroyed) editor.view.updateState(editor.view.state);
});

/** Yjs calls this before the editor learns of the change. */
function guardContent({ local }: Transaction): void {
  if (local || !hasUnknownContent(doc.getXmlFragment(PAGE_FIELD), schema)) return;
  editor.destroy();
  emit("outdated");
}
doc.on("beforeObserverCalls", guardContent);
onBeforeUnmount(() => {
  doc.off("beforeObserverCalls", guardContent);
  editor.destroy();
});

const isEmpty = computed(() => editor.isEmpty);

/** Puts the text with its formatting on the clipboard. Throws when the browser does not allow that. */
async function copyText(): Promise<void> {
  const parts = { "text/html": editor.getHTML(), "text/plain": editor.getText() };
  const blobs = Object.entries(parts).map(([type, text]) => [type, new Blob([text], { type })]);
  // Browsers leave `clipboard` out on plain HTTP, except on localhost. That throws here too.
  await navigator.clipboard.write([new ClipboardItem(Object.fromEntries(blobs))]);
}
defineExpose({ copyText });
</script>

<template>
  <div class="rounded-md border border-input bg-background text-sm">
    <!-- On a phone, the buttons take several rows, which would cover the text. -->
    <div v-if="canEdit" class="z-5 rounded-t-md bg-background md:sticky md:top-(--bar-height)">
      <RichTextToolbar :editor="editor" surface="page" @link="toggleLinkForm" />
      <RichTextLinkForm
        v-if="linkForm"
        :address="linkForm.address"
        @apply="applyLink"
        @remove="removeLink"
        @close="closeLinkForm"
      />
    </div>
    <div class="relative">
      <p
        v-if="isEmpty"
        :aria-hidden="canEdit"
        class="pointer-events-none absolute top-6 left-3 text-muted-foreground"
      >
        {{ canEdit ? messages.placeholder : messages.empty }}
      </p>
      <EditorContent :editor="editor" />
    </div>
  </div>
</template>
