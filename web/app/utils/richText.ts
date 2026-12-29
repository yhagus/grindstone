import createMarkdownIt from "markdown-it";
import type { MarkdownIt, StateInline, Token } from "markdown-it";

/*
 * Reads the restricted Markdown of descriptions and comments. The document that comes out has the shape
 * that Tiptap takes as JSON, so `<RichText>` shows exactly what `<RichTextEditor>` edits.
 */

/** Where a text stands, which decides what formatting it can have. A comment has no headings or rules. */
export type RichTextSurface = "description" | "comment";

/** The headings that a text can have. Deeper ones in the Markdown count as the last one. */
export const HEADING_LEVELS = [1, 2, 3] as const;
type HeadingLevel = (typeof HEADING_LEVELS)[number];

export type RichTextMark =
  | { type: "bold" | "italic" | "strike" | "code" }
  | { type: "link"; attrs: { href: string; title: string | null } };

export type RichTextInline = { marks?: RichTextMark[] } & (
  | { type: "text"; text: string }
  | { type: "hardBreak" }
  | { type: "mention"; attrs: { userId: string; label: string } }
  | { type: "attachment"; attrs: { attachmentId: string; label: string } }
);

export interface RichTextItem {
  type: "listItem" | "taskItem";
  attrs?: { checked: boolean };
  content: RichTextBlock[];
}

export type RichTextBlock =
  | { type: "paragraph"; content?: RichTextInline[] }
  | { type: "heading"; attrs: { level: HeadingLevel }; content?: RichTextInline[] }
  | { type: "codeBlock"; attrs: { language: string | null }; content?: RichTextInline[] }
  | { type: "blockquote"; content: RichTextBlock[] }
  | { type: "bulletList" | "taskList"; content: RichTextItem[] }
  | { type: "orderedList"; attrs: { start: number }; content: RichTextItem[] }
  | { type: "horizontalRule" };

/** A block at the top level, with the Markdown that it came from. */
export interface SourceBlock {
  node: RichTextBlock;
  source: string;
  /** What stands between it and the block before it: line breaks, and spaces on empty lines. */
  before: string;
  /** How many empty paragraphs `before` shows as. */
  emptyBefore: number;
  /** Whether it is a code block without an end, which would take in everything that follows. */
  isOpenEnded: boolean;
}

export interface ParsedRichText {
  blocks: SourceBlock[];
  /** The line breaks and spaces after the last block. */
  after: string;
}

/** Somebody or something that a text refers to, with its name as far as the user may know it. */
export interface RichTextName {
  id: string;
  name: string;
}

/** The names that the API gives for what a text refers to, as `<RichText>` takes them. */
export function toRichTextNames(
  entries: readonly ({ name: string } & ({ userId: string } | { attachmentId: string }))[] = [],
): RichTextName[] {
  return entries.map((entry) => ({
    id: "userId" in entry ? entry.userId : entry.attachmentId,
    name: entry.name,
  }));
}

/** What a text can refer to: a person or a file. */
export type ReferenceKind = "mention" | "attachment";

/** Something to choose for a text, in the list beside the cursor. */
export interface RichTextOption extends RichTextName {
  detail?: string;
}

/**
 * Where a text stands, which decides whom it can mention: on a page the people who can open that, and in a list
 * those who can be assigned there. Without either, all members.
 */
export type MentionPlace = { workspaceId: string } & (
  | { listId?: string; pageId?: undefined }
  | { pageId: string; listId?: undefined }
);

const UUID = "[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}";
const REFERENCE = new RegExp(`^(mention|attachment):(${UUID})$`, "i");
const WEB_ADDRESS = /^(?:https?:\/\/|mailto:)\S/i;
/** The start of a list item that is a task. */
const TASK = /^\[([ xX])\](?:[ \t]+|$)/;
const LINE_BREAK = /\r\n|\r|\n/g;

/** Whether a link in a text may lead to `address`. */
export function isLinkAddress(address: string): boolean {
  return WEB_ADDRESS.test(address);
}

function createReader(surface: RichTextSurface): MarkdownIt {
  const reader = createMarkdownIt({ html: false, linkify: true });
  // What a text cannot have is read as text, and so is what plain text has by accident: indented lines,
  // entities and a line of signs below another one.
  reader.disable(["table", "code", "reference", "lheading", "image", "entity"]);
  if (surface === "comment") reader.disable(["heading", "hr"]);
  reader.validateLink = (address) => isLinkAddress(address) || REFERENCE.test(address);
  // An address stays as somebody wrote it.
  reader.normalizeLink = (address) => address;
  reader.normalizeLinkText = (address) => address;
  // Only a whole address becomes a link by itself, and not a name such as readme.md.
  reader.linkify.set({ fuzzyLink: false, fuzzyEmail: false, fuzzyIP: false });
  reader.inline.ruler.at("newline", readLineBreak);
  return reader;
}

/** Keeps the spaces at the start of the next line, which Markdown drops. */
function readLineBreak(state: StateInline, isSilent: boolean): boolean {
  if (state.src[state.pos] !== "\n") return false;
  if (!isSilent) {
    state.pending = state.pending.trimEnd();
    state.push("softbreak", "br", 0);
  }
  state.pos += 1;
  return true;
}

const readers = new Map<RichTextSurface, MarkdownIt>();

function findReader(surface: RichTextSurface): MarkdownIt {
  const reader = readers.get(surface) ?? createReader(surface);
  readers.set(surface, reader);
  return reader;
}

/** Whether `address` becomes a link in a text without any markup. */
export function isRecognizedAddress(address: string): boolean {
  const match = findReader("description").linkify.matchAtStart(address);
  return isLinkAddress(address) && match?.lastIndex === address.length;
}

/** Reads `text` block by block. */
export function parseRichText(text: string, surface: RichTextSurface): ParsedRichText {
  const breaks = Array.from(
    text.matchAll(LINE_BREAK),
    ({ index, 0: found }) => index + found.length,
  );
  const lineStarts = [0, ...breaks];
  const offsetOf = (line: number): number => lineStarts[line] ?? text.length;
  const readLine = (line: number): string => text.slice(offsetOf(line), offsetOf(line + 1));

  const blocks: SourceBlock[] = [];
  let endLine = 0;
  let endOffset = 0;
  for (const tokens of splitIntoBlocks(findReader(surface).parse(text, {}))) {
    const [opening] = tokens;
    if (!opening?.map) continue;
    const [startLine, lineAfter] = opening.map;
    let lastLine = lineAfter - 1;
    while (lastLine > startLine && readLine(lastLine).trim() === "") lastLine -= 1;

    const start = offsetOf(startLine);
    const source = text.slice(start, offsetOf(lastLine + 1)).replace(/[\r\n]+$/, "");
    if (opening.type === "paragraph_open") keepIndentation(tokens, readLine(startLine));
    const [node] = readBlocks(tokens);
    if (!node) continue;
    // One empty line separates two blocks. Before the first one, each counts.
    const separatingLines = blocks.length > 0 ? 1 : 0;
    blocks.push({
      node,
      source,
      before: text.slice(endOffset, start),
      emptyBefore: Math.max(startLine - endLine - separatingLines, 0),
      isOpenEnded: opening.type === "fence" && !isFenceClosed(opening, source),
    });
    endLine = lastLine + 1;
    endOffset = start + source.length;
  }
  return { blocks, after: text.slice(endOffset) };
}

/** The blocks, with an empty paragraph for each further empty line between them. */
export function listNodes({ blocks }: ParsedRichText): RichTextBlock[] {
  return blocks.flatMap(({ node, emptyBefore }) => [
    ...Array.from({ length: emptyBefore }, (): RichTextBlock => ({ type: "paragraph" })),
    node,
  ]);
}

/** The tokens of each block at the top level. */
function splitIntoBlocks(tokens: readonly Token[]): Token[][] {
  const blocks: Token[][] = [];
  for (const token of tokens) {
    if (token.level === 0 && token.nesting >= 0) blocks.push([]);
    blocks.at(-1)?.push(token);
  }
  return blocks;
}

function isFenceClosed({ markup }: Token, source: string): boolean {
  const [sign = ""] = markup;
  const lines = source.split(LINE_BREAK);
  const last = lines.at(-1)?.trim() ?? "";
  return lines.length > 1 && last.length >= markup.length && last.replaceAll(sign, "") === "";
}

/** Gives a paragraph the spaces before its first line back, which Markdown drops. */
function keepIndentation(tokens: readonly Token[], line: string): void {
  const [first] = tokens.find(({ type }) => type === "inline")?.children ?? [];
  const indentation = /^[ \t]*/.exec(line)?.[0] ?? "";
  if (first?.type === "text") first.content = indentation + first.content;
}

/** Splits the tokens of siblings into those of each. */
function splitSiblings(tokens: readonly Token[]): Token[][] {
  const siblings: Token[][] = [];
  let index = 0;
  while (index < tokens.length) {
    const end = findEnd(tokens, index);
    siblings.push(tokens.slice(index, end + 1));
    index = end + 1;
  }
  return siblings;
}

/** The index of the token that closes the one at `start`, which can be itself. */
function findEnd(tokens: readonly Token[], start: number): number {
  let depth = 0;
  for (let index = start; index < tokens.length; index += 1) {
    depth += tokens[index]?.nesting ?? 0;
    if (depth === 0) return index;
  }
  return tokens.length - 1;
}

function readBlocks(tokens: readonly Token[]): RichTextBlock[] {
  return splitSiblings(tokens)
    .map(readBlock)
    .filter((block) => block !== undefined);
}

function readBlock(tokens: readonly Token[]): RichTextBlock | undefined {
  const [opening] = tokens;
  const inner = tokens.slice(1, -1);
  switch (opening?.type) {
    case "paragraph_open":
      return { type: "paragraph", content: readInlineContent(inner) };
    case "heading_open": {
      const depth = Number(opening.tag.slice(1));
      const level = HEADING_LEVELS.find((known) => known === depth) ?? 3;
      return { type: "heading", attrs: { level }, content: readInlineContent(inner) };
    }
    case "fence": {
      const code = opening.content.replace(/\n$/, "");
      return {
        type: "codeBlock",
        attrs: { language: opening.info.trim() || null },
        content: code ? [{ type: "text", text: code }] : [],
      };
    }
    case "blockquote_open":
      return { type: "blockquote", content: fillBlocks(readBlocks(inner)) };
    case "bullet_list_open":
      return readBulletList(inner);
    case "ordered_list_open": {
      const start = Number(opening.attrGet("start") ?? 1);
      return { type: "orderedList", attrs: { start }, content: readItems(inner).map(toListItem) };
    }
    case "hr":
      return { type: "horizontalRule" };
    default:
      return undefined;
  }
}

/** What holds blocks has at least one in Tiptap. */
function fillBlocks(blocks: RichTextBlock[]): RichTextBlock[] {
  return blocks.length > 0 ? blocks : [{ type: "paragraph" }];
}

/** The tokens inside each item of a list. */
function readItems(tokens: readonly Token[]): Token[][] {
  return splitSiblings(tokens).map((item) => item.slice(1, -1));
}

function toListItem(tokens: readonly Token[]): RichTextItem {
  return { type: "listItem", content: fillBlocks(readBlocks(tokens)) };
}

/** A list is one of tasks when all of its items are. Otherwise, the boxes stay text. */
function readBulletList(tokens: readonly Token[]): RichTextBlock {
  const items = readItems(tokens);
  const boxes = items.map(findTaskBox);
  if (boxes.includes(undefined)) return { type: "bulletList", content: items.map(toListItem) };
  const content = items.map((item, index): RichTextItem => {
    const [box = "", state] = boxes[index] ?? [];
    const [text] = item[1]?.children ?? [];
    if (text) text.content = text.content.slice(box.length);
    return { ...toListItem(item), type: "taskItem", attrs: { checked: state !== " " } };
  });
  return { type: "taskList", content };
}

/** The box that the item starts with, and its state. The Markdown says whether the box is escaped. */
function findTaskBox([paragraph, inline]: readonly Token[]): RegExpExecArray | undefined {
  if (paragraph?.type !== "paragraph_open") return undefined;
  return TASK.exec(inline?.content ?? "") ?? undefined;
}

function readInlineContent(tokens: readonly Token[]): RichTextInline[] {
  return tokens.flatMap(({ children }) => readInline(children ?? []));
}

function readInline(tokens: readonly Token[]): RichTextInline[] {
  const nodes: RichTextInline[] = [];
  const openMarks: RichTextMark[] = [];

  function add(node: RichTextInline, innermost?: RichTextMark): void {
    if (node.type === "text" && node.text === "") return;
    const marks = dropRepeated(innermost ? [...openMarks, innermost] : openMarks);
    const previous = nodes.at(-1);
    if (node.type === "text" && previous?.type === "text" && isSameMarks(previous.marks, marks)) {
      previous.text += node.text;
    } else nodes.push(marks.length > 0 ? { ...node, marks } : node);
  }

  for (const sibling of splitReferences(tokens)) {
    if ("reference" in sibling) add(sibling.reference);
    else {
      const { token } = sibling;
      if (token.type === "text") add({ type: "text", text: token.content });
      else if (token.type === "code_inline")
        add({ type: "text", text: token.content }, { type: "code" });
      else if (token.tag === "br") add({ type: "hardBreak" });
      else if (token.nesting === 1) openMarks.push(readMark(token));
      else if (token.nesting === -1) openMarks.pop();
    }
  }
  return nodes;
}

function readAttribute(token: Token, name: string): string | null {
  const value = token.attrGet(name);
  return value === null ? null : String(value);
}

/** The tokens, with one node in place of all those of a link to a person or a file. */
function splitReferences(
  tokens: readonly Token[],
): ({ token: Token } | { reference: RichTextInline })[] {
  const parts: ({ token: Token } | { reference: RichTextInline })[] = [];
  for (let index = 0; index < tokens.length; index += 1) {
    const token = tokens[index];
    if (!token) continue;
    const [, kind, id] = REFERENCE.exec(readAttribute(token, "href") ?? "") ?? [];
    if (token.type === "link_open" && kind && id) {
      const end = findEnd(tokens, index);
      const label = tokens.slice(index + 1, end).map(({ content }) => content);
      parts.push({ reference: toReference(kind, id.toLowerCase(), label.join("")) });
      index = end;
    } else parts.push({ token });
  }
  return parts;
}

function toReference(kind: string, id: string, label: string): RichTextInline {
  return kind.toLowerCase() === "mention"
    ? { type: "mention", attrs: { userId: id, label: label.replace(/^@/, "") } }
    : { type: "attachment", attrs: { attachmentId: id, label } };
}

function readMark(token: Token): RichTextMark {
  if (token.type === "strong_open") return { type: "bold" };
  if (token.type === "em_open") return { type: "italic" };
  if (token.type === "s_open") return { type: "strike" };
  const href = readAttribute(token, "href") ?? "";
  return { type: "link", attrs: { href, title: readAttribute(token, "title") } };
}

/** Markdown can have a mark inside itself, which changes nothing. */
function dropRepeated(marks: readonly RichTextMark[]): RichTextMark[] {
  return marks.filter(
    ({ type }, index) => marks.findIndex((other) => other.type === type) === index,
  );
}

function isSameMarks(
  marks: readonly RichTextMark[] = [],
  others: readonly RichTextMark[],
): boolean {
  return JSON.stringify(marks) === JSON.stringify(others);
}

/** How many characters the API counts in `text`. */
export function countCharacters(text: string): number {
  return Array.from(text).length;
}

/** Says which references of a text may stay. */
export type ReferenceFilter = (kind: ReferenceKind, id: string) => boolean;

/** A reference as the editor writes it, or as somebody types it. */
const WRITTEN_REFERENCE = new RegExp(
  `\\[(?:\\\\.|[^\\]\\\\])*\\]\\((mention|attachment):(${UUID})\\)`,
  "gi",
);

/** Whether `text` refers to anybody or anything that `isKept` refuses. What stands in code refers to nothing. */
export function hasOtherReferences(text: string, isKept: ReferenceFilter): boolean {
  return listReferences(listNodes(parseRichText(text, "description"))).some(
    ({ kind, id }) => !isKept(kind, id),
  );
}

/** Puts the Markdown of `describe` in the place of the references that `isKept` refuses. */
export function replaceOtherReferences(
  text: string,
  isKept: ReferenceFilter,
  describe: (kind: ReferenceKind, id: string) => string,
): string {
  const { blocks, after } = parseRichText(text, "description");
  const written = blocks.map(({ node, source, before }) => {
    const refused = listReferences([node]).filter(({ kind, id }) => !isKept(kind, id));
    if (refused.length === 0) return before + source;
    const isRefused = (id: string): boolean =>
      refused.some((reference) => reference.id === id.toLowerCase());
    return (
      before +
      source.replace(WRITTEN_REFERENCE, (reference, kind: string, id: string) => {
        if (!isRefused(id)) return reference;
        const isMention = kind.toLowerCase() === "mention";
        return describe(isMention ? "mention" : "attachment", id.toLowerCase());
      })
    );
  });
  return written.join("") + after;
}

function listReferences(blocks: readonly RichTextBlock[]): { kind: ReferenceKind; id: string }[] {
  return listTextBlocks(blocks)
    .flat()
    .flatMap((node) => {
      if (node.type === "mention") return { kind: node.type, id: node.attrs.userId };
      return node.type === "attachment" ? { kind: node.type, id: node.attrs.attachmentId } : [];
    });
}

/** What stands in each paragraph, heading and code block, also inside lists and quotes. */
function listTextBlocks(blocks: readonly RichTextBlock[]): RichTextInline[][] {
  return blocks.flatMap((block) => {
    switch (block.type) {
      case "horizontalRule":
        return [];
      case "blockquote":
        return listTextBlocks(block.content);
      case "bulletList":
      case "taskList":
      case "orderedList":
        return block.content.flatMap(({ content }) => listTextBlocks(content));
      default:
        return [block.content ?? []];
    }
  });
}

/** The first line of a comment with any words, without its formatting. `nameReference` says what a reference is called. */
export function readFirstLine(
  comment: string,
  nameReference: (kind: ReferenceKind, id: string) => string,
): string {
  const lines = listTextBlocks(listNodes(parseRichText(comment, "comment"))).flatMap((nodes) =>
    nodes
      .map((node) => {
        switch (node.type) {
          case "text":
            return node.text;
          case "hardBreak":
            return "\n";
          case "mention":
            return nameReference(node.type, node.attrs.userId);
          case "attachment":
            return nameReference(node.type, node.attrs.attachmentId);
        }
      })
      .join("")
      .split("\n"),
  );
  return lines.map((line) => line.trim()).find(Boolean) ?? "";
}

/** Writes `text` so that Markdown reads none of it as formatting. */
export function escapeMarkdown(text: string): string {
  return text.replace(/[\\`*_~[\]<>]/g, "\\$&");
}

/** The start of a longer text, up to the last word that fits. */
export function shortenText(text: string, mostCharacters: number): string {
  if (countCharacters(text) <= mostCharacters) return text;
  const start = [...text].slice(0, mostCharacters - 1).join("");
  const lastSpace = start.lastIndexOf(" ");
  return `${lastSpace > 0 ? start.slice(0, lastSpace) : start}…`;
}
