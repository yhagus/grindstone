/** A column is narrower than most of what scrolls, so its edges are too. */
const EDGE = { edge: 40, step: 10 };
/** What does something of its own when somebody presses it. */
const CONTROLS = "button, input, label, [role=alert]";

export interface DraggedCard {
  itemId: string;
  /** The column that it comes from. */
  from: string;
}

/**
 * Drags a card to another column of `board`, which scrolls sideways, with `usePointerDrag()`. The target is the
 * value of a column, which it has in `data-column`. What scrolls in it is marked with `data-column-cards`.
 */
export function useCardDrag(
  board: Readonly<Ref<HTMLElement | null>>,
  onDrop: (card: DraggedCard, to: string) => void,
): ReturnType<typeof usePointerDrag<DraggedCard, string>> {
  /**
   * The column at the pointer, also below its end, because a column is only as long as its cards. Beside the
   * board, it is the one at that edge.
   */
  function findColumn({ x, y }: { x: number; y: number }): HTMLElement | undefined {
    if (!board.value) return undefined;
    const { left, right, top } = board.value.getBoundingClientRect();
    if (y < top) return undefined;
    const within = Math.min(Math.max(x, left), right);
    const columns = [...board.value.querySelectorAll<HTMLElement>("[data-column]")];
    return columns.find((column) => {
      const edges = column.getBoundingClientRect();
      return within >= edges.left && within <= edges.right;
    });
  }

  const drag = usePointerDrag<DraggedCard, string>({
    findTarget: (point) => findColumn(point)?.dataset.column,
    onDrop(card, to) {
      if (to !== card.from) onDrop(card, to);
    },
    scrollNear(point) {
      if (!board.value) return;
      const { left, right } = board.value.getBoundingClientRect();
      const sideways = findScrollStep(point.x, left, right, EDGE);
      board.value.scrollBy({ left: sideways, behavior: "instant" });
      const cards = findColumn(point)?.querySelector("[data-column-cards]");
      if (!cards) return;
      const { top, bottom } = cards.getBoundingClientRect();
      const down = findScrollStep(point.y, top, bottom, EDGE);
      cards.scrollBy({ top: down, behavior: "instant" });
    },
  });

  return {
    ...drag,
    startDrag(event, card) {
      if (event.target instanceof Element && event.target.closest(CONTROLS)) return;
      drag.startDrag(event, card);
    },
  };
}
