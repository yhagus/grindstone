import type { EditorView } from "@tiptap/pm/view";

/** Wider than the list, so that it stays inside the frame. */
const PICKER_ROOM = 272;

/** Where the list for something to put into the text goes: below `position`, as a style inside `frame`. */
export function placeBelowText(
  view: EditorView,
  frame: HTMLElement,
  position: number,
): { left: string; top: string } {
  const box = frame.getBoundingClientRect();
  const cursor = view.coordsAtPos(position);
  const farthest = Math.max(box.width - PICKER_ROOM, 0);
  return {
    left: `${Math.min(cursor.left - box.left, farthest)}px`,
    top: `${cursor.bottom - box.top + 4}px`,
  };
}
