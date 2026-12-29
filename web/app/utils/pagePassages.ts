import type { Node } from "@tiptap/pm/model";
import type { EditorState } from "@tiptap/pm/state";
import {
  absolutePositionToRelativePosition,
  relativePositionToAbsolutePosition,
  ySyncPluginKey,
} from "@tiptap/y-tiptap";
import * as Y from "yjs";

/*
 * Passages: pieces of the text of a page that a thread or a work item is about. Node.js can import this file, so
 * it uses nothing from Vue or Nuxt.
 */

/** Where a passage is in the document that an editor shows now. */
export interface PassageRange {
  from: number;
  to: number;
}

/**
 * Where a passage is whatever others write around it, as the API takes and gives it: two positions in the Yjs
 * document, encoded by `Y.encodeRelativePosition()`, in Base64.
 */
export interface PassageAnchor {
  start: string;
  end: string;
}

/** To which side a position in the Yjs document sticks when something is written there. */
const TO_NEXT = 0;
const TO_PREVIOUS = -1;

/** The API keeps no more of what was selected. */
const MOST_QUOTED = 1000;

/** What stands in a text for a node within it, one character for each position. */
function describeLeaf({ type }: Node): string {
  return type.name === "hardBreak" ? " " : "…";
}

/** The text and the nodes within a line between the ends of `range`, or `undefined` when there is no text. */
export function findText(doc: Node, { from, to }: PassageRange): PassageRange | undefined {
  let found: PassageRange | undefined;
  doc.nodesBetween(from, to, (node, position) => {
    if (!node.isInline) return;
    const end = Math.min(to, position + node.nodeSize);
    found = { from: found?.from ?? Math.max(from, position), to: end };
  });
  return found && quoteText(doc, found) ? found : undefined;
}

/** The text in `range` as plain text, up to `most` characters. */
export function quoteText(doc: Node, { from, to }: PassageRange, most = MOST_QUOTED): string {
  return doc.textBetween(from, to, " ", describeLeaf).trim().slice(0, most);
}

/** What brings the document of the editor and that of Yjs together. */
interface DocumentBinding {
  doc: Y.Doc;
  type: Y.XmlFragment;
  mapping: Parameters<typeof relativePositionToAbsolutePosition>[3];
}

function readBinding(state: EditorState): DocumentBinding | undefined {
  const { doc, type, binding } = ySyncPluginKey.getState(state) ?? {};
  return doc && type && binding ? { doc, type, mapping: binding.mapping } : undefined;
}

function encodePosition(
  { doc, type, mapping }: DocumentBinding,
  position: number,
  side: number,
): string | undefined {
  const relative = absolutePositionToRelativePosition(position, type, mapping);
  const place = Y.createAbsolutePositionFromRelativePosition(relative, doc);
  if (!place) return undefined;
  const sticking = Y.createRelativePositionFromTypeIndex(place.type, place.index, side);
  return encodeBase64(Y.encodeRelativePosition(sticking));
}

function decodePosition(
  { doc, type, mapping }: DocumentBinding,
  encoded: string,
): number | undefined {
  const relative = Y.decodeRelativePosition(decodeBase64(encoded));
  return relativePositionToAbsolutePosition(doc, type, relative, mapping) ?? undefined;
}

/**
 * The anchor of `range`, whose ends come from `findText()`. What others write beside the passage stays outside.
 * `undefined` when the Yjs document does not have this text, which it has right after each edit.
 */
export function toAnchor(state: EditorState, range: PassageRange): PassageAnchor | undefined {
  const binding = readBinding(state);
  if (!binding) return undefined;
  try {
    const start = encodePosition(binding, range.from, TO_NEXT);
    const end = encodePosition(binding, range.to, TO_PREVIOUS);
    return start && end ? { start, end } : undefined;
  } catch {
    // The library throws when the two documents differ.
    return undefined;
  }
}

/**
 * Where the anchor, such as the `place` of a thread, leads in the document of `state`. `undefined` when the text is
 * gone, and also when its block was written anew. Only the API can find it again then.
 */
export function toRange(
  state: EditorState,
  { start, end }: PassageAnchor,
): PassageRange | undefined {
  const binding = readBinding(state);
  if (!binding) return undefined;
  try {
    const from = decodePosition(binding, start);
    const to = decodePosition(binding, end);
    if (from === undefined || to === undefined) return undefined;
    if (from >= to || to > state.doc.content.size) return undefined;
    return findText(state.doc, { from, to });
  } catch {
    // It comes from outside, so it can be anything.
    return undefined;
  }
}

/** `Uint8Array.prototype.toBase64()` is missing in browsers that the application supports. */
function encodeBase64(bytes: Uint8Array): string {
  return btoa(String.fromCharCode(...bytes));
}

function decodeBase64(encoded: string): Uint8Array {
  return Uint8Array.from(atob(encoded), (character) => character.charCodeAt(0));
}

/** What somebody chose, from where they started to where they are. */
export interface TextChoice {
  anchor: number;
  head: number;
}

/** What a key adds to a choice: a word, or the rest of a block. */
export type ChoiceStep = "word" | "block";

/**
 * Chooses text with keys where there is no cursor, for somebody who may not edit it. At least one word is always
 * chosen, so that it can be seen where they are. Without `isExtending`, the choice moves on to the next or previous
 * word or block. `undefined` in a page without text.
 */
export function moveChoice(
  doc: Node,
  { anchor, head }: TextChoice,
  step: ChoiceStep,
  direction: 1 | -1,
  isExtending: boolean,
): TextChoice | undefined {
  const units = listUnits(doc, step);
  if (units.length === 0) return undefined;
  const isForward = head >= anchor;
  const headAt = isForward
    ? units.findLastIndex(({ from }) => from < head)
    : units.findIndex(({ to }) => to > head);
  const anchorAt = isForward
    ? units.findIndex(({ to }) => to > anchor)
    : units.findLastIndex(({ from }) => from < anchor);

  const current = units[headAt];
  // The rest of the word or block comes before the next one.
  const isPartial =
    current !== undefined &&
    (direction === 1 ? isForward && current.to > head : !isForward && current.from < head);
  const nextAt = Math.min(Math.max(headAt + (isPartial ? 0 : direction), 0), units.length - 1);
  const next = units[nextAt];
  const start = units[isExtending ? Math.max(anchorAt, 0) : nextAt];
  if (!next || !start) return undefined;

  const isNextForward = nextAt >= (isExtending ? anchorAt : nextAt);
  const isAnchorKept = isExtending && anchor !== head && isNextForward === isForward;
  const edge = isNextForward ? start.from : start.to;
  return { anchor: isAnchorKept ? anchor : edge, head: isNextForward ? next.to : next.from };
}

function listUnits(doc: Node, step: ChoiceStep): PassageRange[] {
  const units: PassageRange[] = [];
  doc.descendants((node, position) => {
    if (!node.isTextblock) return;
    const text = node.textBetween(0, node.content.size, undefined, describeLeaf);
    const pattern = step === "word" ? /\S+/g : /\S(?:.*\S)?/gs;
    for (const { 0: unit, index } of text.matchAll(pattern)) {
      const from = position + 1 + index;
      units.push({ from, to: from + unit.length });
    }
  });
  return units;
}
