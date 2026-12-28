/**
 * Keeps the focus in `frame` when `source` changes the rows in it, which have `data-place`. A row that moves
 * would lose it, and one that goes gives it to the row in its place. Without any row, the frame gets it.
 */
export function useKeptFocus(
  frame: Readonly<Ref<HTMLElement | null>>,
  source: () => unknown,
): {
  /** The place of the row with the focus. For a control around the list, it is how many rows come before it. */
  findPlace(): number;
  /** Leads to the link in the row at `place`, or else its first button. After the last row, it is that one. */
  focusPlace(place: number): void;
} {
  const listRows = (): HTMLElement[] => [
    ...(frame.value?.querySelectorAll<HTMLElement>("[data-place]") ?? []),
  ];

  function findPlace(): number {
    const { activeElement } = document;
    const rows = listRows();
    const place = rows.findIndex((row) => row.contains(activeElement));
    if (place >= 0 || !activeElement) return place;
    const isBefore = (row: HTMLElement): boolean =>
      Boolean(row.compareDocumentPosition(activeElement) & Node.DOCUMENT_POSITION_FOLLOWING);
    return rows.filter(isBefore).length;
  }

  function focusPlace(place: number): void {
    const rows = listRows();
    const row = rows[Math.min(Math.max(place, 0), rows.length - 1)];
    const control =
      row?.querySelector<HTMLElement>("a") ?? row?.querySelector<HTMLElement>("button");
    if (control) control.focus();
    else frame.value?.focus({ preventScroll: true });
  }

  watch(source, async () => {
    const { activeElement } = document;
    if (!(activeElement instanceof HTMLElement) || !frame.value?.contains(activeElement)) return;
    const place = findPlace();
    await nextTick();
    if (document.activeElement !== document.body) return;
    if (activeElement.isConnected) activeElement.focus({ preventScroll: true });
    if (document.activeElement === document.body) focusPlace(place);
  });

  return { findPlace, focusPlace };
}
