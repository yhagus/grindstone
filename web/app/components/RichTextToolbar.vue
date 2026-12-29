<script setup lang="ts">
import {
  AtSign,
  Bold,
  Code,
  Heading1,
  Heading2,
  Heading3,
  Italic,
  Link,
  List,
  ListChecks,
  ListOrdered,
  Minus,
  Paperclip,
  Plus,
  Redo2,
  SquareCode,
  Strikethrough,
  TextQuote,
  Underline,
  Undo2,
} from "@lucide/vue";
import type { ChainedCommands } from "@tiptap/core";
import type { Editor } from "@tiptap/vue-3";
import type { Component } from "vue";

import { richTextMessages } from "~/messages/richText";

/** The buttons of the editor. Tab reaches one of them, and the arrow keys the others. */
const props = defineProps<{
  editor: Editor;
  /** A page also has underlining, its own blocks and buttons for its history, which a phone has no keys for. */
  surface: RichTextSurface | "page";
  canMention?: boolean;
  canAttach?: boolean;
  isDisabled?: boolean;
}>();
const emit = defineEmits<{ link: []; mention: []; attach: []; insert: [] }>();

type ControlName = keyof typeof richTextMessages.en.controls;

interface Control {
  name: ControlName;
  icon: Component;
  run: () => void;
  /** Whether the formatting is on at the cursor. Absent for what only puts something in. */
  isOn?: boolean;
}

/** The keys that the editor has for a control, together with Ctrl or Cmd. */
const KEYS: Partial<Record<ControlName, string>> = {
  heading1: "Alt+1",
  heading2: "Alt+2",
  heading3: "Alt+3",
  bold: "B",
  italic: "I",
  underline: "U",
  strike: "Shift+S",
  code: "E",
  bulletList: "Shift+8",
  orderedList: "Shift+7",
  taskList: "Shift+9",
  blockquote: "Shift+B",
  codeBlock: "Alt+C",
  undo: "Z",
  redo: "Shift+Z",
};
const [MODIFIER] = nameModifiedPress("");

const messages = useMessages(richTextMessages);
const toolbar = useTemplateRef("toolbar");
const reachable = ref<ControlName>("bold");

function change(edit: (chain: ChainedCommands) => ChainedCommands): () => void {
  return () => void edit(props.editor.chain().focus()).run();
}

const controls = computed((): Control[] => {
  const { editor, surface, canMention, canAttach } = props;
  const headings = (["heading1", "heading2", "heading3"] as const).map((name, index): Control => {
    const level = HEADING_LEVELS[index] ?? 1;
    return {
      name,
      icon: [Heading1, Heading2, Heading3][index] ?? Heading1,
      run: change((chain) => chain.toggleHeading({ level })),
      isOn: editor.isActive("heading", { level }),
    };
  });
  const rule: Control = {
    name: "rule",
    icon: Minus,
    run: change((chain) => chain.setHorizontalRule()),
  };
  const isPage = surface === "page";
  const underline: Control = {
    name: "underline",
    icon: Underline,
    run: change((chain) => chain.toggleUnderline()),
  };
  const tasks: Control = {
    name: "taskList",
    icon: ListChecks,
    run: change((chain) => chain.toggleTaskList()),
  };
  const insert: Control = { name: "insert", icon: Plus, run: () => emit("insert") };
  const history: Control[] = [
    { name: "undo", icon: Undo2, run: change((chain) => chain.undo()) },
    { name: "redo", icon: Redo2, run: change((chain) => chain.redo()) },
  ];
  const formats: Control[] = [
    { name: "bold", icon: Bold, run: change((chain) => chain.toggleBold()) },
    { name: "italic", icon: Italic, run: change((chain) => chain.toggleItalic()) },
    ...(isPage ? [underline] : []),
    { name: "strike", icon: Strikethrough, run: change((chain) => chain.toggleStrike()) },
    { name: "code", icon: Code, run: change((chain) => chain.toggleCode()) },
    { name: "bulletList", icon: List, run: change((chain) => chain.toggleBulletList()) },
    { name: "orderedList", icon: ListOrdered, run: change((chain) => chain.toggleOrderedList()) },
    tasks,
    { name: "blockquote", icon: TextQuote, run: change((chain) => chain.toggleBlockquote()) },
    { name: "codeBlock", icon: SquareCode, run: change((chain) => chain.toggleCodeBlock()) },
    { name: "link", icon: Link, run: () => emit("link") },
  ];
  return [
    ...(isPage ? [insert, ...history] : []),
    ...(surface === "comment" ? [] : headings),
    // Tiptap knows each of them under the same name.
    ...formats.map((format) => ({ ...format, isOn: editor.isActive(format.name) })),
    ...(surface === "comment" ? [] : [rule]),
    ...(canMention ? [{ name: "mention" as const, icon: AtSign, run: () => emit("mention") }] : []),
    ...(canAttach
      ? [
          {
            name: isPage ? ("file" as const) : ("attachment" as const),
            icon: Paperclip,
            run: () => emit("attach"),
          },
        ]
      : []),
  ];
});

function describeControl(name: ControlName): string {
  const label = messages.value.controls[name];
  return KEYS[name] ? `${label} (${MODIFIER}+${KEYS[name]})` : label;
}

/** Where a key leads in a row of `count` buttons. */
function findTarget(key: string, index: number, count: number): number | undefined {
  if (key === "ArrowRight") return (index + 1) % count;
  if (key === "ArrowLeft") return (index + count - 1) % count;
  if (key === "Home") return 0;
  return key === "End" ? count - 1 : undefined;
}

function handleKeydown(event: KeyboardEvent): void {
  const { value: shown } = controls;
  const index = shown.findIndex(({ name }) => name === reachable.value);
  const target = findTarget(event.key, index, shown.length);
  if (target === undefined) return;
  event.preventDefault();
  toolbar.value?.querySelectorAll("button")[target]?.focus();
}
</script>

<template>
  <!-- A press leaves the focus and the selection in the editor. -->
  <div
    ref="toolbar"
    role="toolbar"
    :aria-label="messages.toolbar"
    class="flex flex-wrap gap-0.5 border-b p-1"
    @keydown="handleKeydown"
    @mousedown.prevent
  >
    <Button
      v-for="{ name, icon, run, isOn } in controls"
      :key="name"
      type="button"
      variant="ghost"
      size="icon-xs"
      class="touch-target aria-pressed:bg-theme-subtle aria-pressed:text-theme-text"
      :tabindex="name === reachable ? 0 : -1"
      :aria-label="messages.controls[name]"
      :title="describeControl(name)"
      :aria-pressed="isOn"
      :disabled="isDisabled"
      @focus="reachable = name"
      @click="run"
    >
      <component :is="icon" aria-hidden="true" />
    </Button>
  </div>
</template>
