<script setup lang="ts">
import { Extension } from "@tiptap/core";
import type { Range } from "@tiptap/core";
import { Fragment, Slice } from "@tiptap/pm/model";
import { exitSuggestion, Suggestion } from "@tiptap/suggestion";
import { Editor, EditorContent } from "@tiptap/vue-3";

import { richTextMessages } from "~/messages/richText";
import { listRichTextExtensions } from "~/utils/richTextExtensions";
import { createRichTextSource } from "~/utils/richTextSource";

/**
 * Edits the Markdown in the model with formatting. The model changes only when the user edits something, and
 * what they leave alone keeps its Markdown. Use it through `<RichTextField>`, which loads it on demand.
 */
const props = defineProps<{
  surface: RichTextSurface;
  /** The attributes of the text field, such as its name for assistive technology. */
  attributes: Record<string, string>;
  isDisabled?: boolean;
  mentions?: readonly RichTextName[];
  attachments?: readonly RichTextName[];
  mentionPlace?: MentionPlace;
  files?: readonly RichTextName[];
  openAttachment?: (attachmentId: string) => void;
}>();
const model = defineModel<string>({ required: true });
const emit = defineEmits<{ ready: [] }>();

const messages = useMessages(richTextMessages);
const frame = useTemplateRef("frame");
const pickerList = useTemplateRef("pickerList");

/** People that the user just mentioned. The API names them only once the text is saved. */
const chosenPeople = shallowRef<readonly RichTextName[]>([]);
provideRichTextNames({
  findName: (kind, id) =>
    kind === "mention"
      ? (findRichTextName(props.mentions, id) ?? findRichTextName(chosenPeople.value, id))
      : findRichTextName(props.attachments, id),
  openAttachment: props.openAttachment && ((id) => props.openAttachment?.(id)),
});

/** What the user is choosing for the text, beside the cursor. `range` is what it takes the place of. */
type Picker = { range: Range } & ({ kind: "people"; query: string } | { kind: "files" });
const picker = shallowRef<Picker>();
const pickerPosition = ref({ left: "0px", top: "0px" });
const activeOptionId = ref<string>();
const fileOptions = computed((): RichTextOption[] =>
  (props.files ?? []).map(({ id, name }) => ({ id, name })),
);
/** The address in the open form for links, which is `undefined` for a new one. */
const linkForm = shallowRef<{ address: string | undefined }>();

const source = createRichTextSource();
/** The Markdown of what the editor shows. */
let shown = model.value;
const parsed = parseRichText(shown, props.surface);

const editor = new Editor({
  extensions: [
    ...listRichTextExtensions(props.surface, (text) => text || messages.value.emptyTask),
    ...(props.mentionPlace ? [createMentionSuggestion()] : []),
  ],
  content: { type: "doc", content: listNodes(parsed) },
  editable: !props.isDisabled,
  editorProps: {
    attributes: () => describeField(),
    handleKeyDown: (_view, event) => handleKeyDown(event),
    clipboardTextParser: (text, _context, isPlain) => readPasted(text, isPlain),
  },
  onUpdate: publish,
  onBlur: closePicker,
  onSelectionUpdate() {
    if (picker.value?.kind === "files") closePicker();
  },
});
source.load(editor.state.doc, parsed);
onMounted(() => emit("ready"));
onBeforeUnmount(() => editor.destroy());

function publish(): void {
  const text = source.write(editor.state.doc);
  if (text === shown) return;
  shown = text;
  model.value = text;
}

/** Shows a text that did not come from the user, such as the state after a conflict. */
function show(text: string): void {
  shown = text;
  const loaded = parseRichText(text, props.surface);
  editor
    .chain()
    .setMeta("addToHistory", false)
    .setContent({ type: "doc", content: listNodes(loaded) }, { emitUpdate: false })
    .run();
  source.load(editor.state.doc, loaded);
}

watch(model, (text) => {
  if (text !== shown) show(text);
});
watch(
  () => props.isDisabled,
  (isDisabled) => editor.setEditable(!isDisabled, false),
);

function describeField(): Record<string, string> {
  const { value: optionId } = activeOptionId;
  return {
    role: "textbox",
    "aria-multiline": "true",
    class: "rich-text min-h-16 px-2 py-2",
    ...props.attributes,
    ...(props.isDisabled ? { "aria-disabled": "true" } : {}),
    ...(optionId ? { "aria-activedescendant": optionId } : {}),
  };
}
// The editor asks for its attributes again only when something changes in it.
watch([() => props.attributes, activeOptionId], () => {
  if (!editor.isDestroyed) editor.view.updateState(editor.view.state);
});

/** Reads several pasted lines as Markdown. A single one, or a paste without formatting, stays as it is. */
function readPasted(text: string, isPlain: boolean): Slice {
  const isMarkdown = !isPlain && /[\r\n]/.test(text.trim());
  const blocks = isMarkdown ? listNodes(parseRichText(text, props.surface)) : splitLines(text);
  const nodes = blocks.map((block) => editor.schema.nodeFromJSON(block));
  const isOpen = (index: number): number => (nodes.at(index)?.type.name === "paragraph" ? 1 : 0);
  return new Slice(Fragment.from(nodes), isOpen(0), isOpen(-1));
}

function splitLines(text: string): RichTextBlock[] {
  return text.split(/(?:\r\n?|\n)+/).map((line) => ({
    type: "paragraph",
    content: line ? [{ type: "text", text: line }] : [],
  }));
}

/** Offers people while the user types a name after `@`. */
function createMentionSuggestion(): Extension {
  return Extension.create({
    name: "mentionSuggestion",
    addProseMirrorPlugins() {
      return [
        Suggestion({
          editor: this.editor,
          allowedPrefixes: [" ", "("],
          allow: () => editor.isFocused && !editor.isActive("codeBlock"),
          render: () => ({
            onStart: ({ range, query }) => openPicker({ kind: "people", range, query }),
            onUpdate: ({ range, query }) => openPicker({ kind: "people", range, query }),
            onExit: () => {
              if (picker.value?.kind === "people") picker.value = undefined;
            },
          }),
        }),
      ];
    },
  });
}

/** Wider than the list, so that it stays inside the frame. */
const PICKER_ROOM = 272;

function openPicker(next: Picker): void {
  const box = frame.value?.getBoundingClientRect();
  if (!box) return;
  const cursor = editor.view.coordsAtPos(next.range.from);
  const farthest = Math.max(box.width - PICKER_ROOM, 0);
  pickerPosition.value = {
    left: `${Math.min(cursor.left - box.left, farthest)}px`,
    top: `${cursor.bottom - box.top + 4}px`,
  };
  picker.value = next;
}

function closePicker(): void {
  if (picker.value?.kind === "people") exitSuggestion(editor.view);
  picker.value = undefined;
}

function handleKeyDown(event: KeyboardEvent): boolean {
  if (!picker.value || isComposing(event)) return false;
  if (event.key !== "Escape") return pickerList.value?.handleKey(event.key) ?? false;
  closePicker();
  return true;
}

/** Whether nothing separates the text at `position` from what stands before it. */
function isAfterWord(position: number): boolean {
  const $position = editor.state.doc.resolve(position);
  return $position.parentOffset > 0 && !/\s$/.test($position.nodeBefore?.text ?? "");
}

/** Puts a reference in the place of what the user typed to find it, apart from the words around it. */
function insertReference(node: RichTextInline): void {
  const { value: open } = picker;
  if (!open) return;
  closePicker();
  const { from, to } = open.range;
  const following = editor.state.doc.resolve(to).nodeAfter?.text ?? "";
  const space = { type: "text", text: " " };
  editor
    .chain()
    .focus()
    .insertContentAt(open.range, [
      ...(open.kind === "files" && isAfterWord(from) ? [space] : []),
      node,
      ...(/^\s/.test(following) ? [] : [space]),
    ])
    .run();
}

/** Refers to a file where the cursor is, or was when the user left the text. The focus stays where it is. */
function insertAttachment({ id, name }: RichTextName): void {
  const { from, to } = editor.state.selection;
  editor.commands.insertContentAt({ from, to }, [
    ...(isAfterWord(from) ? [{ type: "text", text: " " }] : []),
    { type: "attachment", attrs: { attachmentId: id, label: name } },
    { type: "text", text: " " },
  ]);
}
defineExpose({ insertAttachment });

function choosePerson({ id, name }: RichTextOption): void {
  chosenPeople.value = [...chosenPeople.value, { id, name }];
  insertReference({ type: "mention", attrs: { userId: id, label: name } });
}

function chooseFile({ id, name }: RichTextOption): void {
  insertReference({ type: "attachment", attrs: { attachmentId: id, label: name } });
}

function startMention(): void {
  const start = isAfterWord(editor.state.selection.from) ? " @" : "@";
  editor.chain().focus().insertContent(start).run();
}

function startAttachment(): void {
  editor.commands.focus();
  const { from, to } = editor.state.selection;
  openPicker({ kind: "files", range: { from, to } });
}

function toggleLinkForm(): void {
  if (linkForm.value) return closeLinkForm();
  const { href } = editor.getAttributes("link");
  linkForm.value = { address: typeof href === "string" ? href : undefined };
}

function closeLinkForm(): void {
  linkForm.value = undefined;
  editor.commands.focus();
}

function applyLink(href: string): void {
  const isNew = editor.state.selection.empty && !editor.isActive("link");
  const chain = editor.chain().focus();
  if (isNew) {
    chain.insertContent({ type: "text", text: href, marks: [{ type: "link", attrs: { href } }] });
  } else chain.extendMarkRange("link").setLink({ href });
  chain.run();
  linkForm.value = undefined;
}

function removeLink(): void {
  editor.chain().focus().extendMarkRange("link").unsetLink().run();
  linkForm.value = undefined;
}
</script>

<template>
  <div
    ref="frame"
    class="relative rounded-md border border-input bg-background text-sm has-[[aria-invalid=true]]:border-destructive"
  >
    <RichTextToolbar
      :editor="editor"
      :surface="surface"
      :can-mention="mentionPlace !== undefined"
      :can-attach="files !== undefined"
      :is-disabled="isDisabled"
      @link="toggleLinkForm"
      @mention="startMention"
      @attach="startAttachment"
    />
    <RichTextLinkForm
      v-if="linkForm"
      :address="linkForm.address"
      @apply="applyLink"
      @remove="removeLink"
      @close="closeLinkForm"
    />
    <EditorContent :editor="editor" />
    <div v-if="picker" class="absolute z-20 max-w-full" :style="pickerPosition">
      <RichTextPeoplePicker
        v-if="picker.kind === 'people' && mentionPlace"
        ref="pickerList"
        v-model:active-option-id="activeOptionId"
        :place="mentionPlace"
        :query="picker.query"
        @choose="choosePerson"
      />
      <RichTextPicker
        v-else
        ref="pickerList"
        v-model:active-option-id="activeOptionId"
        :title="messages.files.title"
        :options="fileOptions"
        :notice="messages.files.none"
        @choose="chooseFile"
      />
    </div>
  </div>
</template>
