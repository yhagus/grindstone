<script setup lang="ts">
import { Extension, getSchema } from "@tiptap/core";
import { Collaboration } from "@tiptap/extension-collaboration";
import { CollaborationCaret } from "@tiptap/extension-collaboration-caret";
import type { Node } from "@tiptap/pm/model";
import type { EditorView } from "@tiptap/pm/view";
import { Editor, EditorContent } from "@tiptap/vue-3";
import type { Transaction } from "yjs";

import { pageContentMessages } from "~/messages/pageContent";
import { pagePassageMessages } from "~/messages/pagePassages";
import { pageTextMessages } from "~/messages/pageText";
import { hasUnknownContent, listPageExtensions, PAGE_FIELD } from "~/utils/pageExtensions";
import { PageHighlighting } from "~/utils/pageHighlighting";
import { listDrawnPageExtensions } from "~/utils/pageNodeViews";
import { PagePassageMarks } from "~/utils/pagePassageMarks";
import type { PageDocument } from "~/utils/pageSession";

/**
 * Edits the text of a page together with others. It belongs to one document, so give it the ID of that as
 * `key`, and only one whose content this version of the application knows. `isSaved` tells whether the API has
 * all of it.
 */
const props = defineProps<{
  document: PageDocument;
  canEdit: boolean;
  isSaved: boolean;
  /** Waits a moment for edits that are on their way. */
  finishSaving: () => Promise<void>;
  workspaceId: string;
  workspaceSlug: string;
  pageId: string;
}>();
/** Something arrived that this version does not know. The editor has ended, before it could delete that. */
const emit = defineEmits<{ outdated: [] }>();

const messages = useMessages(pageTextMessages);
const contentTexts = useMessages(pageContentMessages);
const passageTexts = useMessages(pagePassageMessages);
const { canComment } = usePagePassages();
const { canCreate } = useWorkItemCreation();
const frame = useTemplateRef<HTMLElement>("frame");
const pickerList = useTemplateRef("pickerList");
const helpId = useId();
const { doc, awareness } = props.document;
const schema = getSchema(listPageExtensions());

const {
  extension: pickerExtension,
  picker,
  position: pickerPosition,
  close: closePicker,
  start: startPicker,
} = usePagePicker(() => editor, frame);
const activeOptionId = ref<string>();

/** What to say about the keys for the text. */
const help = computed(() => {
  const { readerHelp, keyHelp } = passageTexts.value;
  const blockHelp = contentTexts.value.help;
  if (!canComment.value && !canCreate.value) return props.canEdit ? blockHelp : "";
  return [
    props.canEdit ? blockHelp : readerHelp,
    ...(canComment.value ? [keyHelp.comment(joinPassageKeys("comment"))] : []),
    ...(canCreate.value ? [keyHelp.createItem(joinPassageKeys("createItem"))] : []),
    keyHelp.menu(joinPassageKeys("menu")),
  ].join(" ");
});

const editor: Editor = new Editor({
  extensions: [
    ...listDrawnPageExtensions(
      {
        describeTask: (text) => text || contentTexts.value.emptyTask,
        describeToggle: (isOpen) => contentTexts.value.section[isOpen ? "close" : "open"],
      },
      describeNode,
    ),
    PageHighlighting,
    PagePassageMarks,
    pickerExtension,
    // Tab moves between the cells of a table, so it does not always lead out of the text.
    Extension.create({
      name: "pageToolKeys",
      addKeyboardShortcuts: () => ({ "Alt-F10": focusTools }),
    }),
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
  editorProps: {
    attributes: () => describeField(),
    handleKeyDown: (_view, event) => handleKeyDown(event),
    handlePaste: (_view, event) => handlePaste(event),
    handleDrop: (view, event, _slice, isMoved) => !isMoved && handleDrop(view, event),
  },
  onBlur: closePicker,
});
usePassageTracking(editor, untilSaved);
const { linkForm, toggleLinkForm, closeLinkForm, applyLink, removeLink } = useRichTextLinks(editor);

const referenceKeys = shallowRef<ReadonlySet<string>>(listReferenceKeys(editor.state.doc));
editor.on("transaction", ({ transaction }) => {
  if (!transaction.docChanged) return;
  const keys = listReferenceKeys(transaction.doc);
  // Most changes are of the text around the references.
  if ([...keys].join() !== [...referenceKeys.value].join()) referenceKeys.value = keys;
});
const { find: findReference, noteChosen } = usePageReferences(
  props.workspaceId,
  props.pageId,
  referenceKeys,
  () => props.isSaved,
);
const attachments = usePageAttachments(props.workspaceId, props.pageId, () => props.canEdit);
providePageResources({
  workspaceSlug: props.workspaceSlug,
  canEdit: computed(() => props.canEdit),
  findReference,
  requestLink: (id) => attachments.requestLink(id),
  download: (id) => attachments.download(id),
});

async function untilSaved(): Promise<boolean> {
  if (props.isSaved) return true;
  await props.finishSaving();
  // The outcome comes with the next update of the props.
  await nextTick();
  return props.isSaved;
}

/** What a reference is called now, in a text that the user copies. */
function describeNode(node: Node): string {
  const reference = readReference(node);
  return describePageReference(
    reference && (findReference(reference) ?? reference),
    contentTexts.value.references,
  );
}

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
    ...(help.value ? { "aria-describedby": helpId } : {}),
    ...(activeOptionId.value ? { "aria-activedescendant": activeOptionId.value } : {}),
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
watch([messages, activeOptionId, help], () => {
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

/** Tiptap calls an empty table empty too, which shows and needs no invitation to write. */
const isEmpty = computed(() => {
  const { childCount, firstChild } = editor.state.doc;
  return (
    childCount === 0 ||
    (childCount === 1 && firstChild?.type.name === "paragraph" && firstChild.childCount === 0)
  );
});

/** What became of the files that the user chose last, which is read out. */
const fileNotice = ref("");
let addedNames: string[] = [];
const { uploads, remainingLimits, addFiles, retry, cancel } = usePageFiles(
  editor,
  attachments,
  ({ id, name }, { type, size }) => {
    noteChosen({ kind: "attachment", id, name, contentType: type, sizeBytes: size });
    // Several can arrive shortly after each other, and each has to be read out.
    addedNames = [...addedNames, name];
    fileNotice.value = contentTexts.value.files.attached(addedNames.join(", "));
  },
);
const fileInput = useTemplateRef<HTMLInputElement>("fileInput");

function handleFiles(files: readonly File[], position?: number): void {
  const { withoutStorage, notLoaded } = contentTexts.value.files;
  if (remainingLimits.value) {
    fileNotice.value = "";
    addedNames = [];
    addFiles(files, position);
    return;
  }
  fileNotice.value = attachments.files.value ? withoutStorage : notLoaded;
  // The reason can be over by the next attempt.
  void attachments.reload();
}

function handleFileChoice(): void {
  if (!fileInput.value) return;
  handleFiles([...(fileInput.value.files ?? [])]);
  // Otherwise the same file could not be chosen again.
  fileInput.value.value = "";
}

async function handleCancel(upload: AttachmentUpload): Promise<void> {
  fileNotice.value = "";
  const outcome = await cancel(upload);
  if (outcome === "cancelled") {
    fileNotice.value = contentTexts.value.files.cancelled(upload.file.name);
  }
}

/** Office programs add a picture of the text that they copy, and there the text is what the user wants. */
function handlePaste({ clipboardData }: ClipboardEvent): boolean {
  const files = [...(clipboardData?.files ?? [])];
  if (files.length === 0) return false;
  const html = clipboardData?.getData("text/html") ?? "";
  if (new DOMParser().parseFromString(html, "text/html").body.textContent.trim()) return false;
  handleFiles(files);
  return true;
}

function handleDrop(view: EditorView, event: DragEvent): boolean {
  const files = [...(event.dataTransfer?.files ?? [])];
  if (files.length === 0) return false;
  // Otherwise the browser would leave the page to show the file.
  event.preventDefault();
  handleFiles(files, view.posAtCoords({ left: event.clientX, top: event.clientY })?.pos);
  return true;
}

/** What the user is looking for in a dialog, to link to it. */
const wantedReference = ref<"page" | "workItem">();
const { search: searchBlocks, insert: insertBlockAt } = usePageBlocks(
  () => editor,
  (request) => {
    if (request === "file") fileInput.value?.click();
    else wantedReference.value = request;
  },
);
const blockOptions = computed(() =>
  picker.value?.kind === "blocks" ? searchBlocks(picker.value.query) : [],
);

function chooseBlock({ id }: RichTextOption): void {
  const { value: open } = picker;
  if (!open) return;
  closePicker();
  insertBlockAt(id, open.range);
}

function choosePerson({ id, name }: RichTextOption): void {
  const { value: open } = picker;
  if (!open) return;
  closePicker();
  noteChosen({ kind: "user", id, name });
  editor
    .chain()
    .focus()
    .insertContentAt(open.range, [
      { type: "mention", attrs: { id } },
      { type: "text", text: " " },
    ])
    .run();
}

function chooseReference(reference: Omit<PageReference, "available">): void {
  noteChosen(reference);
  wantedReference.value = undefined;
  const type = reference.kind === "page" ? "pageReference" : "workItemReference";
  editor
    .chain()
    .insertContent([
      { type, attrs: { id: reference.id } },
      { type: "text", text: " " },
    ])
    .run();
}

function handleKeyDown(event: KeyboardEvent): boolean {
  if (!picker.value || isComposing(event)) return false;
  if (event.key !== "Escape") return pickerList.value?.handleKey(event.key) ?? false;
  closePicker();
  return true;
}

/** The buttons for the block at the cursor come first, because they are the ones that change with it. */
function focusTools(): boolean {
  const target =
    frame.value?.querySelector<HTMLElement>("[data-page-controls] :is(button, select):enabled") ??
    frame.value?.querySelector<HTMLElement>("[role=toolbar] [tabindex='0']");
  target?.focus();
  return target !== undefined && target !== null;
}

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
  <div ref="frame" class="relative rounded-md border border-input bg-background text-sm">
    <!-- On a phone, the toolbar takes several rows, which would cover the text, so only the buttons for the
         block at the cursor stay in sight there. -->
    <div
      v-if="canEdit"
      class="contents md:sticky md:top-(--bar-height) md:z-5 md:block"
      @keydown.esc="editor.commands.focus()"
    >
      <RichTextToolbar
        :editor="editor"
        surface="page"
        can-mention
        can-attach
        class="rounded-t-md bg-background"
        @link="toggleLinkForm"
        @insert="startPicker('blocks')"
        @mention="startPicker('people')"
        @attach="fileInput?.click()"
      />
      <RichTextLinkForm
        v-if="linkForm"
        :address="linkForm.address"
        class="bg-background"
        @apply="applyLink"
        @remove="removeLink"
        @close="closeLinkForm"
      />
      <PageBlockControls
        :editor="editor"
        class="max-md:sticky max-md:top-(--bar-height) max-md:z-5"
      />
    </div>
    <p :id="helpId" class="sr-only">{{ help }}</p>
    <input
      ref="fileInput"
      type="file"
      multiple
      hidden
      :accept="remainingLimits && toAcceptedFiles(remainingLimits.allowedTypes)"
      @change="handleFileChoice"
    />
    <ul
      v-if="uploads.length > 0"
      :aria-label="contentTexts.files.uploads"
      class="divide-y border-b px-3"
    >
      <li v-for="upload in uploads" :key="upload.id">
        <WorkItemAttachmentUpload
          :upload="upload"
          @cancel="handleCancel(upload)"
          @retry="retry(upload)"
        />
      </li>
    </ul>
    <p role="status" :class="fileNotice ? 'border-b px-3 py-2 wrap-anywhere' : 'sr-only'">
      {{ fileNotice }}
    </p>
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
    <PagePassageMenu
      :editor="editor"
      :frame="frame"
      :page-id="pageId"
      :can-edit="canEdit"
      :is-covered="picker !== undefined"
      :until-saved="untilSaved"
    />
    <div v-if="picker" class="absolute z-20 max-w-full" :style="pickerPosition">
      <RichTextPeoplePicker
        v-if="picker.kind === 'people'"
        ref="pickerList"
        v-model:active-option-id="activeOptionId"
        :place="{ workspaceId, pageId }"
        :query="picker.query"
        @choose="choosePerson"
      />
      <RichTextPicker
        v-else
        ref="pickerList"
        v-model:active-option-id="activeOptionId"
        :title="contentTexts.blocks.title"
        :options="blockOptions"
        :notice="contentTexts.blocks.none"
        @choose="chooseBlock"
      />
    </div>
    <PageReferenceDialog
      v-if="canEdit"
      :workspace-id="workspaceId"
      :kind="wantedReference"
      @choose="chooseReference"
      @close="wantedReference = undefined"
      @closed="editor.commands.focus()"
    />
  </div>
</template>
