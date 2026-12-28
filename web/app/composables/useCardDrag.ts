/** How far a mouse moves before a press on a card becomes a drag, in pixels. */
const MOUSE_START_DISTANCE = 6;
/** A finger holds still for this long to drag. Moving it earlier scrolls. */
const TOUCH_HOLD_MS = 350;
const TOUCH_SLIP_DISTANCE = 8;
/** Near an edge of what scrolls, the drag scrolls it by this many pixels with each frame. */
const SCROLL_EDGE = 40;
const SCROLL_STEP = 10;
/** What does something of its own when somebody presses it. */
const CONTROLS = "button, input, label, [role=alert]";

export interface DraggedCard {
  itemId: string;
  /** The column that it comes from. */
  from: string;
}

interface Press {
  card: DraggedCard;
  pointerId: number;
  isMouse: boolean;
  x: number;
  y: number;
}

interface CardDrag {
  dragged: Readonly<Ref<DraggedCard | undefined>>;
  pointer: Readonly<Ref<{ x: number; y: number }>>;
  /** The column below the pointer. */
  target: Readonly<Ref<string | undefined>>;
  /** Listen to `pointerdown` on a card with this. It becomes a drag only when the pointer says so. */
  startDrag(event: PointerEvent, card: DraggedCard): void;
  /** Listen to `touchmove` on the board with this, so that a finger that drags does not scroll. */
  handleTouchMove(event: TouchEvent): void;
  /** Listen to `contextmenu` on the board with this. A finger that holds still opens no menu. */
  handleContextMenu(event: Event): void;
}

/**
 * Drags a card to another column of `board`, which scrolls sideways, with a mouse or a finger. Each column has
 * its value in `data-column`, and what scrolls in it is marked with `data-column-cards`. Escape ends the drag
 * without a change.
 */
export function useCardDrag(
  board: Readonly<Ref<HTMLElement | null>>,
  onDrop: (card: DraggedCard, to: string) => void,
): CardDrag {
  const dragged = shallowRef<DraggedCard>();
  const pointer = shallowRef({ x: 0, y: 0 });
  const target = ref<string>();

  let press: Press | undefined;
  let listeners: AbortController | undefined;
  let hold: ReturnType<typeof setTimeout> | undefined;
  let frame: number | undefined;

  function startDrag(event: PointerEvent, card: DraggedCard): void {
    // With Ctrl, the press opens the menu on an Apple device.
    if (event.button !== 0 || event.ctrlKey || !event.isPrimary) return;
    if (event.target instanceof Element && event.target.closest(CONTROLS)) return;
    finish();
    const { pointerId, clientX: x, clientY: y } = event;
    press = { card, pointerId, isMouse: event.pointerType === "mouse", x, y };
    pointer.value = { x, y };
    listeners = new AbortController();
    const { signal } = listeners;
    window.addEventListener("pointermove", handleMove, { signal });
    window.addEventListener("pointerup", handleRelease, { signal });
    window.addEventListener("pointercancel", finish, { signal });
    window.addEventListener("keydown", handleKey, { signal, capture: true });
    if (!press.isMouse) hold = setTimeout(begin, TOUCH_HOLD_MS);
  }

  function begin(): void {
    dragged.value = press?.card;
    target.value = findColumn()?.dataset.column;
    frame = requestAnimationFrame(scrollNearEdge);
  }

  function handleMove({ pointerId, clientX: x, clientY: y }: PointerEvent): void {
    if (!press || pointerId !== press.pointerId) return;
    pointer.value = { x, y };
    if (dragged.value) {
      target.value = findColumn()?.dataset.column;
      return;
    }
    const distance = Math.hypot(x - press.x, y - press.y);
    if (press.isMouse && distance > MOUSE_START_DISTANCE) begin();
    else if (!press.isMouse && distance > TOUCH_SLIP_DISTANCE) finish();
  }

  function handleRelease({ pointerId }: PointerEvent): void {
    if (pointerId !== press?.pointerId) return;
    const card = dragged.value;
    const column = card && findColumn()?.dataset.column;
    finish();
    if (!card) return;
    ignoreNextClick();
    if (column !== undefined && column !== card.from) onDrop(card, column);
  }

  function handleKey(event: KeyboardEvent): void {
    if (!dragged.value || event.key !== "Escape") return;
    // Nothing else closes, such as the open work item.
    event.preventDefault();
    event.stopPropagation();
    finish();
    window.addEventListener("pointerup", ignoreNextClick, { once: true });
  }

  function finish(): void {
    clearTimeout(hold);
    if (frame !== undefined) cancelAnimationFrame(frame);
    listeners?.abort();
    press = undefined;
    dragged.value = undefined;
    target.value = undefined;
  }

  /**
   * The column at the pointer, also below its end, because a column is only as long as its cards. Beside the
   * board, it is the one at that edge.
   */
  function findColumn(): HTMLElement | undefined {
    if (!board.value) return undefined;
    const { x, y } = pointer.value;
    const { left, right, top } = board.value.getBoundingClientRect();
    if (y < top) return undefined;
    const within = Math.min(Math.max(x, left), right);
    const columns = [...board.value.querySelectorAll<HTMLElement>("[data-column]")];
    return columns.find((column) => {
      const edges = column.getBoundingClientRect();
      return within >= edges.left && within <= edges.right;
    });
  }

  function scrollNearEdge(): void {
    const { x, y } = pointer.value;
    if (board.value) {
      const { left, right } = board.value.getBoundingClientRect();
      board.value.scrollBy({ left: findStep(x, left, right), behavior: "instant" });
      const column = findColumn();
      const cards = column?.querySelector("[data-column-cards]");
      const edges = cards?.getBoundingClientRect();
      if (edges)
        cards?.scrollBy({ top: findStep(y, edges.top, edges.bottom), behavior: "instant" });
      target.value = column?.dataset.column;
    }
    frame = requestAnimationFrame(scrollNearEdge);
  }

  onScopeDispose(finish);

  return {
    dragged,
    pointer,
    target,
    startDrag,
    handleTouchMove(event) {
      if (dragged.value && event.cancelable) event.preventDefault();
    },
    handleContextMenu(event) {
      if (dragged.value) event.preventDefault();
    },
  };
}

/** How far to scroll with the pointer at `position` between two edges. */
function findStep(position: number, start: number, end: number): number {
  if (position < start + SCROLL_EDGE) return -SCROLL_STEP;
  return position > end - SCROLL_EDGE ? SCROLL_STEP : 0;
}
