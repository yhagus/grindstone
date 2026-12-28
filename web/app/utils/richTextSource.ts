import type { Mark, Node } from "@tiptap/pm/model";
import { MarkdownSerializer } from "prosemirror-markdown";
import type { MarkdownSerializerState } from "prosemirror-markdown";

import { isRecognizedAddress } from "./richText";
import type { ParsedRichText, SourceBlock } from "./richText";

/**
 * Writes the document of `<RichTextEditor>` as Markdown. A block that the user did not touch keeps the
 * Markdown that it came from, to the letter.
 */
export interface RichTextSource {
  /** Remembers where `doc`, which shows `parsed` and nothing else, came from. */
  load(doc: Node, parsed: ParsedRichText): void;
  write(doc: Node): string;
}

export function createRichTextSource(): RichTextSource {
  let parsed: ParsedRichText = { blocks: [], after: "" };
  let originals: Node[] = [];

  /** An edit leaves the other nodes as they are, but undoing one can put an equal node in the place. */
  function findOriginal(node: Node): number {
    const index = originals.indexOf(node);
    return index >= 0 ? index : originals.findIndex((original) => original.eq(node));
  }

  return {
    load(doc, loaded) {
      parsed = loaded;
      originals = listFilled(doc).map(({ node }) => node);
    },
    write(doc) {
      const filled = listFilled(doc);
      if (filled.length === 0) return parsed.blocks.length === 0 ? parsed.after : "";
      let text = "";
      /** Where the block before stood. `undefined` when it is new or changed. */
      let previousIndex: number | undefined = -1;
      for (const [position, { node, emptyBefore }] of filled.entries()) {
        const index = findOriginal(node);
        const block = parsed.blocks[index];
        const isLast = position === filled.length - 1;
        const isKept = block !== undefined && (isLast || !block.isOpenEnded);
        const isInPlace = isKept && previousIndex !== undefined && index === previousIndex + 1;
        text += writeGap(isInPlace ? block : undefined, emptyBefore, position === 0);
        text += isKept ? block.source : writeBlock(node);
        previousIndex = isKept ? index : undefined;
      }
      return previousIndex === parsed.blocks.length - 1 ? text + parsed.after : text;
    },
  };
}

/** What stands before a block. `original` is that block when it still follows the same one. */
function writeGap(
  original: SourceBlock | undefined,
  emptyBefore: number,
  isFirst: boolean,
): string {
  if (original?.emptyBefore === emptyBefore) return original.before;
  return "\n".repeat(emptyBefore + (isFirst ? 0 : 2));
}

/** The blocks with content, and how many empty paragraphs stand before each. */
function listFilled(doc: Node): { node: Node; emptyBefore: number }[] {
  const filled: { node: Node; emptyBefore: number }[] = [];
  let emptyBefore = 0;
  doc.forEach((node) => {
    if (isEmptyParagraph(node)) emptyBefore += 1;
    else {
      filled.push({ node, emptyBefore });
      emptyBefore = 0;
    }
  });
  return filled;
}

function isEmptyParagraph(node: Node): boolean {
  if (node.type.name !== "paragraph" || node.textContent.trim() !== "") return false;
  return node.children.every(({ isText, type }) => isText || type.name === "hardBreak");
}

function writeBlock(node: Node): string {
  const doc = node.type.schema.topNodeType.create(null, node);
  return serializer.serialize(doc, { tightLists: true });
}

function isLineBreak(node: Node | null): boolean {
  return node?.type.name === "hardBreak";
}

function isInHeading(parent: Node): boolean {
  return parent.type.name === "heading";
}

function isAtLineStart(parent: Node, index: number): boolean {
  return index === 0 || isLineBreak(parent.child(index - 1));
}

/** Whether nothing but spaces stands in the line before the node at `index`. */
function isLineBlank(parent: Node, index: number): boolean {
  if (isAtLineStart(parent, index)) return true;
  const { isText, text } = parent.child(index - 1);
  return isText && !text?.trim() && isLineBlank(parent, index - 1);
}

function writeLineBreak(
  state: MarkdownSerializerState,
  _node: Node,
  parent: Node,
  index: number,
): void {
  if (index === parent.childCount - 1) return;
  if (isInHeading(parent)) state.write(" ");
  // An empty line would end the paragraph, so its break says that it is one.
  else state.write(isLineBlank(parent, index) ? "\\\n" : "\n");
}

function writeText(state: MarkdownSerializerState, node: Node, parent: Node, index: number): void {
  const text = node.text ?? "";
  if (findAddressForm(parent, index)) return state.text(text, false);
  let escaped = escapeText(text);
  if (isInHeading(parent)) {
    if (index === parent.childCount - 1) escaped = escapeHeadingEnd(escaped);
  } else if (isAtLineStart(parent, index)) escaped = escapeLineStart(escaped);
  state.text(escaped, false);
}

/** Escapes what would become formatting, and nothing else, so that plain text stays readable. */
function escapeText(text: string): string {
  return text.replace(/[\\`*_~\]]/g, (character: string, position: number) => {
    const before = text[position - 1] ?? "";
    const after = text[position + 1] ?? "";
    return needsEscape(character, before, after) ? `\\${character}` : character;
  });
}

function needsEscape(character: string, before: string, after: string): boolean {
  switch (character) {
    case "\\":
      return after === "" || /[!-/:-@[-`{-~]/.test(after);
    case "*":
      return !(/\s/.test(before) && /\s/.test(after));
    case "_":
      return !(/[\p{L}\p{N}]/u.test(before) && /[\p{L}\p{N}]/u.test(after));
    case "~":
      return before === "~" || after === "~";
    case "]":
      return after === "" || after === "(";
    default:
      return true;
  }
}

/** Escapes what would make a list, a heading, a quote, a rule or a task out of the line. */
function escapeLineStart(text: string): string {
  return text
    .replace(/^(\s*)([-+*]|#{1,6})(?=\s|$)/, String.raw`$1\$2`)
    .replace(/^(\s*)(>|-(?:\s*-){2,}\s*$)/, String.raw`$1\$2`)
    .replace(/^(\s*\d+)([.)])(?=\s|$)/, String.raw`$1\$2`)
    .replace(/^(\s*)(\[[ xX]\\?\])(?=\s|$)/, String.raw`$1\$2`);
}

/** Markdown drops number signs at the end of a heading. */
function escapeHeadingEnd(text: string): string {
  return text.replace(/(^|\s)(#+\s*)$/, String.raw`$1\$2`);
}

/** How to write a link whose text is its address: as it is, or in brackets where its end is unclear. */
function findAddressForm(parent: Node, index: number): "bare" | "bracketed" | undefined {
  const node = parent.child(index);
  const link = node.marks.find(({ type }) => type.name === "link");
  if (!link || link.attrs.title || node.text !== link.attrs.href) return undefined;
  const before = index > 0 ? parent.child(index - 1) : null;
  const after = parent.maybeChild(index + 1);
  if ([before, after].some((neighbor) => neighbor && link.isInSet(neighbor.marks)))
    return undefined;
  if (!isRecognizedAddress(node.text ?? "")) return undefined;
  const isSeparate =
    node.marks.length === 1 &&
    (!before || isLineBreak(before) || /\s$/.test(before.text ?? "")) &&
    (!after || isLineBreak(after) || /^\s/.test(after.text ?? ""));
  return isSeparate ? "bare" : "bracketed";
}

/** The end of any other link. */
function writeTarget({ attrs }: Mark): string {
  const href = String(attrs.href)
    .replace(/[\s<>]/g, encodeURIComponent)
    .replace(/[()\\]/g, String.raw`\$&`);
  const title = attrs.title ? ` "${String(attrs.title).replace(/["\\]/g, String.raw`\$&`)}"` : "";
  return `](${href}${title})`;
}

function writeReference(state: MarkdownSerializerState, label: string, address: string): void {
  const escaped = label.replace(/\s+/g, " ").replace(/[\\`*_~[\]<]/g, String.raw`\$&`);
  state.write(`[${escaped}](${address})`);
}

/** The fence is longer than any in the code. */
function writeCodeBlock(state: MarkdownSerializerState, node: Node): void {
  const fences = node.textContent.match(/`{3,}/g) ?? [];
  const fence = "`".repeat(Math.max(3, ...fences.map(({ length }) => length + 1)));
  state.write(`${fence}${node.attrs.language ?? ""}\n`);
  state.text(node.textContent, false);
  state.write("\n");
  state.write(fence);
  state.closeBlock(node);
}

function writeOrderedList(state: MarkdownSerializerState, node: Node): void {
  const start = Number(node.attrs.start ?? 1);
  const width = String(start + node.childCount - 1).length + 2;
  state.renderList(node, " ".repeat(width), (index) => `${start + index}. `.padEnd(width));
}

/** The backticks around code, in a number that the code itself does not have. */
function delimitCode({ text = "" }: Node, isOpening: boolean): string {
  const runs = (text.match(/`+/g) ?? []).map(({ length }) => length);
  let length = 1;
  while (runs.includes(length)) length += 1;
  const delimiter = "`".repeat(length);
  // Markdown takes away one space on both sides, if there is anything else.
  const isPadded = /^`|`$/.test(text) || (/^ .* $/.test(text) && text.trim() !== "");
  if (!isPadded) return delimiter;
  return isOpening ? `${delimiter} ` : ` ${delimiter}`;
}

const serializer = new MarkdownSerializer(
  {
    paragraph(state, node) {
      state.renderInline(node);
      state.closeBlock(node);
    },
    heading(state, node) {
      state.write(`${"#".repeat(node.attrs.level)} `);
      state.renderInline(node, false);
      state.closeBlock(node);
    },
    blockquote: (state, node) => state.wrapBlock("> ", null, node, () => state.renderContent(node)),
    codeBlock: writeCodeBlock,
    horizontalRule(state, node) {
      state.write("---");
      state.closeBlock(node);
    },
    bulletList: (state, node) => state.renderList(node, "  ", () => "- "),
    orderedList: writeOrderedList,
    taskList: (state, node) =>
      state.renderList(node, "  ", (index) =>
        node.child(index).attrs.checked ? "- [x] " : "- [ ] ",
      ),
    listItem: (state, node) => state.renderContent(node),
    taskItem: (state, node) => state.renderContent(node),
    hardBreak: writeLineBreak,
    text: writeText,
    mention: (state, { attrs }) =>
      writeReference(state, `@${attrs.label}`, `mention:${attrs.userId}`),
    attachment: (state, { attrs }) =>
      writeReference(state, attrs.label, `attachment:${attrs.attachmentId}`),
  },
  {
    bold: { open: "**", close: "**", mixable: true, expelEnclosingWhitespace: true },
    italic: { open: "*", close: "*", mixable: true, expelEnclosingWhitespace: true },
    strike: { open: "~~", close: "~~", mixable: true, expelEnclosingWhitespace: true },
    link: {
      open(_state, _mark, parent, index) {
        const form = findAddressForm(parent, index);
        if (form === "bare") return "";
        return form === "bracketed" ? "<" : "[";
      },
      // The link ends before the node at `index`.
      close(_state, mark, parent, index) {
        const form = findAddressForm(parent, index - 1);
        if (form === "bare") return "";
        return form === "bracketed" ? ">" : writeTarget(mark);
      },
      mixable: true,
    },
    code: {
      open: (_state, _mark, parent, index) => delimitCode(parent.child(index), true),
      close: (_state, _mark, parent, index) => delimitCode(parent.child(index - 1), false),
      escape: false,
    },
  },
  { hardBreakNodeName: "hardBreak" },
);
