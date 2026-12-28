<script setup lang="ts">
import type { VNodeChild } from "vue";

import { richTextMessages } from "~/messages/richText";

import RichTextReference from "./RichTextReference.vue";

/**
 * Shows the Markdown of a description or a comment. It makes elements out of what it knows and shows
 * everything else as text, so nothing in `text` can become HTML. Use it as `<LazyRichText>`.
 */
const props = defineProps<{
  text: string;
  surface: RichTextSurface;
  /** The names of the people and files in the text, as far as the user may see them. */
  mentions?: readonly RichTextName[];
  attachments?: readonly RichTextName[];
  /** Called with the ID of a file that the user wants to have. Without it, a file is only text. */
  openAttachment?: (attachmentId: string) => void;
}>();

const messages = useMessages(richTextMessages);
provideRichTextNames({
  namePerson: (id) => findRichTextName(props.mentions, id),
  nameAttachment: (id) => findRichTextName(props.attachments, id),
  openAttachment: props.openAttachment && ((id) => props.openAttachment?.(id)),
});

const blocks = computed(() => listNodes(parseRichText(props.text, props.surface)));

function renderBlock(block: RichTextBlock): VNodeChild {
  switch (block.type) {
    case "paragraph":
      return h("p", renderInline(block.content));
    case "heading":
      return h(`h${block.attrs.level}`, renderInline(block.content));
    case "codeBlock":
      return h("pre", { tabindex: 0 }, h("code", renderInline(block.content)));
    case "blockquote":
      return h("blockquote", block.content.map(renderBlock));
    case "bulletList":
      return h("ul", block.content.map(renderItem));
    case "orderedList":
      return h("ol", { start: block.attrs.start }, block.content.map(renderItem));
    case "taskList":
      return h("ul", { "data-type": "taskList" }, block.content.map(renderTask));
    case "horizontalRule":
      return h("hr");
  }
}

function renderItem(item: RichTextItem): VNodeChild {
  return h("li", item.content.map(renderBlock));
}

function renderTask({ attrs, content }: RichTextItem): VNodeChild {
  const [first] = content;
  const text = first?.type === "paragraph" ? readText(first.content) : "";
  const box = h("input", {
    type: "checkbox",
    checked: attrs?.checked,
    disabled: true,
    "aria-label": text || messages.value.emptyTask,
  });
  return h("li", [h("label", box), h("div", content.map(renderBlock))]);
}

function readText(nodes: readonly RichTextInline[] = []): string {
  return nodes
    .map((node) => (node.type === "text" ? node.text : " "))
    .join("")
    .trim();
}

function renderInline(nodes: readonly RichTextInline[] = []): VNodeChild[] {
  return nodes.map((node) => (node.marks ?? []).reduceRight(renderMark, renderLeaf(node)));
}

function renderLeaf(node: RichTextInline): VNodeChild {
  switch (node.type) {
    case "text":
      return node.text;
    case "hardBreak":
      return h("br");
    case "mention":
      return h(RichTextReference, { kind: "mention", id: node.attrs.userId });
    case "attachment":
      return h(RichTextReference, { kind: "attachment", id: node.attrs.attachmentId });
  }
}

const MARK_TAGS = { bold: "strong", italic: "em", strike: "s", code: "code" } as const;

function renderMark(content: VNodeChild, mark: RichTextMark): VNodeChild {
  if (mark.type !== "link") return h(MARK_TAGS[mark.type], [content]);
  const { href, title } = mark.attrs;
  return h("a", { href, title, target: "_blank", rel: "noopener noreferrer" }, [content]);
}

const Content = (): VNodeChild[] => blocks.value.map(renderBlock);
</script>

<template>
  <div class="rich-text"><Content /></div>
</template>
