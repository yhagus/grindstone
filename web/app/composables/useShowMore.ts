/**
 * Loads the next items of a list, such as work items, for the only button in `frame`. When the button goes with
 * the last ones, the focus moves to the first item that came, or to the button that tries again.
 */
export function useShowMore<Item extends { id: string }>(
  frame: Readonly<Ref<HTMLElement | null>>,
  source: {
    load: () => Promise<void>;
    readItems: () => readonly Item[];
    focusItem: (item: Item) => void;
  },
): () => Promise<void> {
  return async () => {
    const known = new Set(source.readItems().map(({ id }) => id));
    await source.load();
    await nextTick();
    // The button is still there, or the user went on meanwhile.
    if (document.activeElement !== document.body) return;
    const button = frame.value?.querySelector("button");
    if (button) return button.focus();
    const added = source.readItems().find(({ id }) => !known.has(id));
    if (added) source.focusItem(added);
  };
}
