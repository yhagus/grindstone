import { Extension } from "@tiptap/core";
import type { Node } from "@tiptap/pm/model";
import { Plugin } from "@tiptap/pm/state";
import { Decoration, DecorationSet } from "@tiptap/pm/view";

import type { PageChange } from "./pageComparison";

/** What stands beside a change, so that its color is not the only sign of it. */
export interface ChangeTexts {
  /** The label of a block, or what a screen reader says before a piece of text. */
  label: string;
  /** What a screen reader says after a piece of text. Nobody needs it after a block. */
  end?: string;
  /** What was different before, for everybody to read. */
  note?: string;
}

/** Marks the labels that lead from one change to the next. */
export const CHANGE_LABEL = "data-change-label";

const TEXT_ELEMENTS: Record<PageChange["change"], string> = {
  added: "ins",
  removed: "del",
  changed: "span",
};

/** Blocks that hold their label, because nothing else can stand before them in what is around them. */
const LABEL_HOLDERS = new Set([
  "listItem",
  "taskItem",
  "tableCell",
  "tableHeader",
  "detailsSummary",
  "detailsContent",
]);

function findLabelPosition(doc: Node, from: number): number {
  const block = doc.nodeAt(from);
  if (!block) return from;
  // Of a row, the first cell holds it.
  if (block.type.name === "tableRow") return block.childCount > 0 ? from + 2 : from;
  return LABEL_HOLDERS.has(block.type.name) ? from + 1 : from;
}

function createText(className: string, text: string): HTMLElement {
  const element = document.createElement("span");
  element.className = className;
  element.textContent = text;
  return element;
}

function createLabel(change: PageChange["change"], { label, note }: ChangeTexts): HTMLElement {
  const element = createText("page-change-label", note ? `${label}: ${note}` : label);
  element.dataset.change = change;
  element.setAttribute(CHANGE_LABEL, "");
  element.tabIndex = -1;
  return element;
}

function markBlock(doc: Node, { change, from, to }: PageChange, texts: ChangeTexts): Decoration[] {
  return [
    Decoration.node(from, to, { class: "page-change", "data-change": change }),
    // Whatever else is drawn at this place belongs to what the block holds, so it comes after the label.
    Decoration.widget(findLabelPosition(doc, from), () => createLabel(change, texts), { side: -3 }),
  ];
}

function markText({ change, from, to }: PageChange, texts: ChangeTexts): Decoration[] {
  const { label, end = "", note } = texts;
  return [
    Decoration.inline(from, to, {
      nodeName: TEXT_ELEMENTS[change],
      class: "page-text-change",
      "data-change": change,
    }),
    // Where two changes meet, the end of the first comes before the start of the second.
    Decoration.widget(from, () => createText("sr-only", ` ${label}: `), { side: -1 }),
    ...(note
      ? [Decoration.widget(to, () => createText("page-change-note", note), { side: -2 })]
      : []),
    Decoration.widget(to, () => createText("sr-only", ` ${end} `), { side: -2 }),
  ];
}

/**
 * Shows `changes` in a text that has both states of a page. They are only on the screen, and the text has to
 * stay as it is. `describe` says what each is.
 */
export function createPageChangeMarks(
  changes: readonly PageChange[],
  describe: (change: PageChange) => ChangeTexts,
): Extension {
  function draw(doc: Node): DecorationSet {
    const decorations = changes.flatMap((change) =>
      change.isText ? markText(change, describe(change)) : markBlock(doc, change, describe(change)),
    );
    return DecorationSet.create(doc, decorations);
  }

  return Extension.create({
    name: "pageChangeMarks",
    addProseMirrorPlugins: () => {
      const plugin: Plugin<DecorationSet> = new Plugin<DecorationSet>({
        state: {
          init: (_config, { doc }) => draw(doc),
          apply: (_transaction, marks) => marks,
        },
        props: { decorations: (state) => plugin.getState(state) },
      });
      return [plugin];
    },
  });
}
