<script setup lang="ts">
import {
  ArrowDownToLine,
  ArrowLeftToLine,
  ArrowRightToLine,
  ArrowUpToLine,
  Captions,
  CornerDownLeft,
  Download,
  FoldVertical,
  PanelLeft,
  PanelTop,
  SquareDashed,
  TableCellsMerge,
  Trash2,
} from "@lucide/vue";
import type { ChainedCommands } from "@tiptap/core";
import type { Editor } from "@tiptap/vue-3";
import type { Component } from "vue";

import { pageContentMessages } from "~/messages/pageContent";

/**
 * What the user can do with the block at the cursor of a page, such as the rows of a table or the language of a
 * code block. Everything works by touch and with Tab.
 */
const props = defineProps<{ editor: Editor }>();

const messages = useMessages(pageContentMessages);
const { findReference, download } = usePageResources();

const blocks = computed(() => listControlledBlocks(props.editor.state.selection));
const names = computed(() => blocks.value.map(({ name }) => name));
const medium = computed(() =>
  blocks.value.find(({ name }) => name === "image" || name === "video"),
);

function change(edit: (chain: ChainedCommands) => ChainedCommands): () => void {
  return () => void edit(props.editor.chain().focus()).run();
}

type ControlName = Extract<
  keyof typeof pageContentMessages.en.controls,
  | "rowAbove"
  | "rowBelow"
  | "columnBefore"
  | "columnAfter"
  | "deleteRow"
  | "deleteColumn"
  | "headerRow"
  | "headerColumn"
  | "mergeOrSplit"
  | "deleteTable"
>;
interface TableControl {
  name: ControlName;
  icon: Component;
  /** Buttons that delete show their words, because their icons are the same. */
  hasLabel?: boolean;
  isDisabled?: boolean;
  run: () => void;
}
const tableControls = computed((): TableControl[] => [
  { name: "rowAbove", icon: ArrowUpToLine, run: change((chain) => chain.addRowBefore()) },
  { name: "rowBelow", icon: ArrowDownToLine, run: change((chain) => chain.addRowAfter()) },
  { name: "columnBefore", icon: ArrowLeftToLine, run: change((chain) => chain.addColumnBefore()) },
  { name: "columnAfter", icon: ArrowRightToLine, run: change((chain) => chain.addColumnAfter()) },
  { name: "headerRow", icon: PanelTop, run: change((chain) => chain.toggleHeaderRow()) },
  { name: "headerColumn", icon: PanelLeft, run: change((chain) => chain.toggleHeaderColumn()) },
  {
    name: "mergeOrSplit",
    icon: TableCellsMerge,
    isDisabled: !props.editor.can().mergeOrSplit(),
    run: change((chain) => chain.mergeOrSplit()),
  },
  { name: "deleteRow", icon: Trash2, hasLabel: true, run: change((chain) => chain.deleteRow()) },
  {
    name: "deleteColumn",
    icon: Trash2,
    hasLabel: true,
    run: change((chain) => chain.deleteColumn()),
  },
  {
    name: "deleteTable",
    icon: Trash2,
    hasLabel: true,
    run: change((chain) => chain.deleteTable()),
  },
]);

/** The value of an attribute at the cursor, as a choice in a list. Empty without one. */
function readAttribute(node: string, attribute: string): string {
  const value: unknown = props.editor.getAttributes(node)[attribute];
  return typeof value === "string" || typeof value === "number" ? String(value) : "";
}

const alignment = computed({
  get: () => readAttribute("tableCell", "align") || readAttribute("tableHeader", "align"),
  set: (align) => change((chain) => chain.setCellAttribute("align", align || null))(),
});

const language = computed({
  get: () => readAttribute("codeBlock", "language"),
  set: (chosen) =>
    change((chain) => chain.updateAttributes("codeBlock", { language: chosen || null }))(),
});
/** Also the one of the block when somebody typed another name for it. */
const languages = computed(() => ({
  "": messages.value.controls.noLanguage,
  ...(language.value ? { [language.value]: language.value } : {}),
  ...CODE_LANGUAGES,
}));

const calloutKind = computed({
  get: () => readAttribute("callout", "kind"),
  set: (kind) => change((chain) => chain.updateAttributes("callout", { kind }))(),
});

/** In pixels. The text is never wider than `medium`. */
const WIDTHS = { small: "240", medium: "480" };
const width = computed({
  get: () => (medium.value ? readAttribute(medium.value.name, "width") : ""),
  set: (chosen) => changeMedium({ width: chosen ? Number(chosen) : null }),
});
const widths = computed(() => {
  const { full, small, medium: middle, other } = messages.value.controls.widths;
  return {
    "": full,
    ...(width.value ? { [width.value]: `${other}: ${width.value} px` } : {}),
    [WIDTHS.small]: small,
    [WIDTHS.medium]: middle,
  };
});

function changeMedium(attributes: { width: number | null } | { alt: string | null }): void {
  const { value: shown } = medium;
  if (shown) change((chain) => chain.updateAttributes(shown.name, attributes))();
}

const isDescribing = ref(false);
const alternative = computed(() => {
  const alt: unknown = medium.value?.node.attrs.alt;
  return typeof alt === "string" ? alt : undefined;
});

const fileBlock = computed(() => medium.value ?? blocks.value.find(({ name }) => name === "file"));
const attachmentId = computed(() =>
  fileBlock.value ? String(fileBlock.value.node.attrs.attachmentId) : "",
);
const canDownload = computed(
  () => findReference({ kind: "attachment", id: attachmentId.value })?.available === true,
);
const hasDownloadFailed = ref(false);
watch(attachmentId, () => {
  hasDownloadFailed.value = false;
});

async function handleDownload(): Promise<void> {
  hasDownloadFailed.value = false;
  try {
    await download(attachmentId.value);
  } catch {
    hasDownloadFailed.value = true;
  }
}

const labelled = "touch-target shrink-0";
</script>

<template>
  <div
    v-if="blocks.length > 0"
    role="group"
    :aria-label="messages.controls.title"
    data-page-controls
    class="flex items-center gap-1 overflow-x-auto border-b bg-background p-1 pointer-coarse:py-0"
  >
    <div
      v-if="names.includes('table')"
      role="group"
      :aria-label="messages.controls.table"
      class="contents"
    >
      <Button
        v-for="{ name, icon, hasLabel, isDisabled, run } in tableControls"
        :key="name"
        type="button"
        variant="ghost"
        :size="hasLabel ? 'xs' : 'icon-xs'"
        :class="labelled"
        :aria-label="messages.controls[name]"
        :title="messages.controls[name]"
        :disabled="isDisabled"
        @mousedown.prevent
        @click="run"
      >
        <component :is="icon" aria-hidden="true" />
        <template v-if="hasLabel">{{ messages.controls[name] }}</template>
      </Button>
      <NativeSelect v-model="alignment" class="shrink-0" :aria-label="messages.controls.align">
        <option value="">{{ messages.controls.alignments.default }}</option>
        <option value="left">{{ messages.controls.alignments.left }}</option>
        <option value="center">{{ messages.controls.alignments.center }}</option>
        <option value="right">{{ messages.controls.alignments.right }}</option>
      </NativeSelect>
    </div>

    <NativeSelect
      v-if="names.includes('codeBlock')"
      v-model="language"
      class="shrink-0"
      :aria-label="messages.controls.language"
    >
      <option v-for="(label, value) in languages" :key="value" :value="value">{{ label }}</option>
    </NativeSelect>

    <template v-if="names.includes('callout')">
      <NativeSelect
        v-model="calloutKind"
        class="shrink-0"
        :aria-label="messages.controls.calloutKind"
      >
        <option v-for="kind in CALLOUT_KINDS" :key="kind" :value="kind">
          {{ messages.callouts[kind] }}
        </option>
      </NativeSelect>
      <Button
        type="button"
        variant="ghost"
        size="icon-xs"
        :class="labelled"
        :aria-label="messages.controls.unwrapCallout"
        :title="messages.controls.unwrapCallout"
        @mousedown.prevent
        @click="change((chain) => chain.lift('callout'))()"
      >
        <SquareDashed aria-hidden="true" />
      </Button>
    </template>

    <Button
      v-if="names.includes('details')"
      type="button"
      variant="ghost"
      size="icon-xs"
      :class="labelled"
      :aria-label="messages.controls.unwrapDetails"
      :title="messages.controls.unwrapDetails"
      @mousedown.prevent
      @click="change((chain) => chain.unsetDetails())()"
    >
      <FoldVertical aria-hidden="true" />
    </Button>

    <template v-if="medium">
      <NativeSelect v-model="width" class="shrink-0" :aria-label="messages.controls.width">
        <option v-for="(label, value) in widths" :key="value" :value="value">{{ label }}</option>
      </NativeSelect>
      <Button
        type="button"
        variant="ghost"
        size="xs"
        :class="labelled"
        @click="isDescribing = true"
      >
        <Captions aria-hidden="true" />{{ messages.controls.alternative }}
      </Button>
      <PageAlternativeDialog
        v-model:open="isDescribing"
        :text="alternative"
        @apply="changeMedium({ alt: $event || null })"
      />
    </template>
    <template v-if="fileBlock">
      <Button
        v-if="canDownload"
        type="button"
        variant="ghost"
        size="xs"
        :class="labelled"
        @click="handleDownload"
      >
        <Download aria-hidden="true" />{{ messages.controls.download }}
      </Button>
      <Button
        type="button"
        variant="ghost"
        size="xs"
        :class="labelled"
        @mousedown.prevent
        @click="change((chain) => chain.deleteSelection())()"
      >
        <Trash2 aria-hidden="true" />{{ messages.controls.remove }}
      </Button>
      <p v-if="hasDownloadFailed" role="alert" class="shrink-0 text-destructive">
        {{ messages.files.downloadFailed }}
      </p>
    </template>

    <Button
      type="button"
      variant="ghost"
      size="xs"
      :class="labelled"
      @mousedown.prevent
      @click="writeBelow(editor)"
    >
      <CornerDownLeft aria-hidden="true" />{{ messages.controls.writeBelow }}
    </Button>
  </div>
</template>
