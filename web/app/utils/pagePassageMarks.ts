import { Extension } from "@tiptap/core";
import type { Node } from "@tiptap/pm/model";
import { Plugin, PluginKey } from "@tiptap/pm/state";
import type { EditorState, Transaction } from "@tiptap/pm/state";
import type { Mapping } from "@tiptap/pm/transform";
import { Decoration, DecorationSet } from "@tiptap/pm/view";
import type { EditorView } from "@tiptap/pm/view";
import { ySyncPluginKey } from "@tiptap/y-tiptap";

import { findText, quoteText, toAnchor, toRange } from "./pagePassages.ts";
import type { PassageAnchor, PassageRange } from "./pagePassages.ts";

/** A passage to show in the text. */
export interface PassageMark extends PassageAnchor {
  /** For a thread, the ID of its first comment. */
  id: string;
  /** What it belongs to: a thread, the comment that the user is writing, or the address of the page. */
  kind: "thread" | "draft" | "link";
  /** Whether it is the one that the user is looking at. */
  isActive: boolean;
}

interface TrackedPassage {
  mark: PassageMark;
  /** Absent while its text is not there. */
  range?: PassageRange;
  /** What its text was when edits of others took that away. It can come back, as when somebody undoes a deletion. */
  lostText?: string;
}

interface MarksState {
  passages: readonly TrackedPassage[];
  decorations: DecorationSet;
  /**
   * How often edits of others took away a part of a passage, or brought back its text, so that the API may know
   * its place better.
   */
  outdated: number;
}

const MARKS = new PluginKey<MarksState>("pagePassageMarks");

function draw(doc: Node, passages: readonly TrackedPassage[]): DecorationSet {
  const decorations = passages.flatMap(({ mark: { id, kind, isActive }, range }) =>
    range
      ? Decoration.inline(range.from, range.to, {
          nodeName: "mark",
          class: "page-passage",
          "data-passage": id,
          "data-kind": kind,
          ...(isActive ? { "data-active": "" } : {}),
        })
      : [],
  );
  return DecorationSet.create(doc, decorations);
}

function mapRange(doc: Node, range: PassageRange, mapping: Mapping): PassageRange | undefined {
  const from = mapping.map(range.from, 1);
  const to = mapping.map(range.to, -1);
  return from < to ? findText(doc, { from, to }) : undefined;
}

/**
 * Shows passages in the text of a page, for this reader alone: nothing of it gets into the document. A passage
 * follows every edit. Edits of the user move it with the text, also when they split its paragraph, after which the
 * Yjs document has lost its place. So its anchor is made anew after each of them, and edits of others are followed
 * with that. The extension has to come after `Collaboration`, whose plugin brings both documents together first.
 */
export const PagePassageMarks = Extension.create({
  name: "pagePassageMarks",
  priority: 10,
  addProseMirrorPlugins() {
    /** Where each passage is in the Yjs document, by its ID. */
    const anchors = new Map<string, PassageAnchor>();

    function show(
      marks: readonly PassageMark[],
      before: MarksState,
      state: EditorState,
    ): MarksState {
      const passages = marks.map((mark): TrackedPassage => {
        const known = before.passages.find(({ mark: { id } }) => id === mark.id);
        const isKnown = known?.mark.start === mark.start && known.mark.end === mark.end;
        if (isKnown && known.range) return { mark, range: known.range };
        const range = toRange(state, mark);
        // The API can be behind the edits of the user.
        if (!range && known?.range) return { mark, range: known.range };
        anchors.set(mark.id, { start: mark.start, end: mark.end });
        return { mark, range };
      });
      for (const id of anchors.keys()) {
        if (!marks.some((mark) => mark.id === id)) anchors.delete(id);
      }
      return { ...before, passages, decorations: draw(state.doc, passages) };
    }

    function follow(transaction: Transaction, before: MarksState, state: EditorState): MarksState {
      const isOfOthers = isChangeOfOthers(transaction);
      let { outdated } = before;
      const passages = before.passages.map((passage): TrackedPassage => {
        const { mark, range: former, lostText } = passage;
        if (!isOfOthers) {
          return { ...passage, range: former && mapRange(state.doc, former, transaction.mapping) };
        }
        const range = toRange(state, anchors.get(mark.id) ?? mark) ?? toRange(state, mark);
        if (range) {
          if (former && getLength(range) < getLength(former)) outdated += 1;
          return { mark, range };
        }
        const text = former ? quoteText(transaction.before, former) : lostText;
        const isThere = text !== undefined && readText(state.doc).includes(text);
        if (former || isThere) outdated += 1;
        // Whoever asked about a text that is there does not ask again for it.
        return { mark, lostText: isThere ? undefined : text };
      });
      return { passages, decorations: draw(state.doc, passages), outdated };
    }

    return [
      new Plugin<MarksState>({
        key: MARKS,
        state: {
          init: () => ({ passages: [], decorations: DecorationSet.empty, outdated: 0 }),
          apply(transaction, before, _formerState, state) {
            const marks: readonly PassageMark[] | undefined = transaction.getMeta(MARKS);
            const followed = transaction.docChanged ? follow(transaction, before, state) : before;
            return marks ? show(marks, followed, state) : followed;
          },
        },
        view: () => ({
          update({ state }, formerState) {
            if (state.doc === formerState.doc) return;
            for (const { mark, range } of MARKS.getState(state)?.passages ?? []) {
              const anchor = range && toAnchor(state, range);
              if (anchor) anchors.set(mark.id, anchor);
            }
          },
        }),
        props: { decorations: (state) => MARKS.getState(state)?.decorations },
      }),
    ];
  },
});

/** Whether the Yjs document brought the change, as it does for the edits of others and for undo. */
export function isChangeOfOthers(transaction: Transaction): boolean {
  const change: { isChangeOrigin?: boolean } | undefined = transaction.getMeta(ySyncPluginKey);
  return change?.isChangeOrigin ?? false;
}

function getLength({ from, to }: PassageRange): number {
  return to - from;
}

function readText(doc: Node): string {
  return quoteText(doc, { from: 0, to: doc.content.size }, Infinity);
}

/** Shows these passages in place of those before. */
export function showPassageMarks(view: EditorView, marks: readonly PassageMark[]): void {
  view.dispatch(view.state.tr.setMeta(MARKS, marks).setMeta("addToHistory", false));
}

/** Where the passages are that are shown, by their IDs. Those whose text is not there are missing. */
export function readPassages(state: EditorState): ReadonlyMap<string, PassageRange> {
  const { passages = [] } = MARKS.getState(state) ?? {};
  return new Map(passages.flatMap(({ mark: { id }, range }) => (range ? [[id, range]] : [])));
}

/** The present anchor of a passage that is shown, or `undefined` when its text is not there. */
export function readAnchor(state: EditorState, id: string): PassageAnchor | undefined {
  const range = readPassages(state).get(id);
  return range && toAnchor(state, range);
}

/** Rises each time that the API may know the place of a passage better. */
export function countOutdated(state: EditorState): number {
  return MARKS.getState(state)?.outdated ?? 0;
}

/** The IDs of the threads about the text in `range`, or beside it when that is only a cursor. */
export function listThreadsAt(state: EditorState, { from, to }: PassageRange): string[] {
  const { passages = [] } = MARKS.getState(state) ?? {};
  return passages.flatMap(({ mark, range }) =>
    mark.kind === "thread" && range && range.from <= to && range.to >= from ? [mark.id] : [],
  );
}
