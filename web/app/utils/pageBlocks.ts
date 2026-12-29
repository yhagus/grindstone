import type { Editor, JSONContent, Range } from "@tiptap/core";
import type { Node } from "@tiptap/pm/model";
import { NodeSelection } from "@tiptap/pm/state";
import type { Selection } from "@tiptap/pm/state";

/** The blocks that have controls of their own. */
const CONTROLLED_BLOCKS = [
  "table",
  "codeBlock",
  "diagram",
  "callout",
  "details",
  "image",
  "video",
  "file",
] as const;
type ControlledBlockName = (typeof CONTROLLED_BLOCKS)[number];

export interface ControlledBlock {
  name: ControlledBlockName;
  node: Node;
  /** Where it starts and ends in the text. */
  range: Range;
}

function findControlledName(node: Node): ControlledBlockName | undefined {
  return CONTROLLED_BLOCKS.find((name) => name === node.type.name);
}

/** The blocks with controls around the cursor, from the outermost to the innermost, each kind once. */
export function listControlledBlocks(selection: Selection): ControlledBlock[] {
  const { $from } = selection;
  const blocks = new Map<ControlledBlockName, ControlledBlock>();
  function add(node: Node, from: number): void {
    const name = findControlledName(node);
    if (!name) return;
    // The inner one of two takes the place of the outer one.
    blocks.delete(name);
    blocks.set(name, { name, node, range: { from, to: from + node.nodeSize } });
  }
  for (let depth = 1; depth <= $from.depth; depth += 1) add($from.node(depth), $from.before(depth));
  if (selection instanceof NodeSelection) add(selection.node, selection.from);
  return [...blocks.values()];
}

/**
 * Where a block of the type `name` can go near `position`, without splitting the text there: in the place of an
 * empty paragraph, or else behind the block that has the position.
 */
export function findBlockPlace(text: Node, position: number, name: string): Range {
  const type = text.type.schema.nodes[name];
  const $position = text.resolve(Math.min(position, text.content.size));
  const { parent, depth } = $position;
  if (type && parent.type.name === "paragraph" && parent.content.size === 0) {
    const index = $position.index(depth - 1);
    if ($position.node(depth - 1).canReplaceWith(index, index + 1, type)) {
      return { from: $position.before(), to: $position.after() };
    }
  }
  for (let level = depth; level >= 0; level -= 1) {
    const index = $position.indexAfter(level);
    if (type && $position.node(level).canReplaceWith(index, index, type)) {
      const place = level === depth ? $position.pos : $position.after(level + 1);
      return { from: place, to: place };
    }
  }
  return { from: text.content.size, to: text.content.size };
}

/**
 * Puts `block` near `position` and returns where it ends. A paragraph follows when nothing else would, so that
 * the user can write on below it, also without a keyboard.
 */
export function insertBlock(
  editor: Editor,
  position: number,
  block: JSONContent & { type: string },
): number {
  const { doc } = editor.state;
  const place = findBlockPlace(doc, position, block.type);
  const isLast = doc.resolve(place.to).nodeAfter === null;
  const size = editor.schema.nodeFromJSON(block).nodeSize;
  editor.commands.insertContentAt(place, isLast ? [block, { type: "paragraph" }] : block, {
    updateSelection: false,
  });
  return place.from + size;
}

/** Starts a paragraph behind the innermost block with controls at the cursor, which some keyboards cannot leave. */
export function writeBelow(editor: Editor): void {
  const block = listControlledBlocks(editor.state.selection).at(-1);
  if (!block) return;
  editor
    .chain()
    .focus()
    .insertContentAt(block.range.to, { type: "paragraph" }, { updateSelection: false })
    .setTextSelection(block.range.to + 1)
    .run();
}
