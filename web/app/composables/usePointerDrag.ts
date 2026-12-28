/** How far a mouse moves before a press becomes a drag, in pixels. */
const MOUSE_START_DISTANCE = 6;
/** A finger holds still for this long to drag. Moving it earlier scrolls. */
const TOUCH_HOLD_MS = 350;
const TOUCH_SLIP_DISTANCE = 8;
/** Near an edge of what scrolls, the drag scrolls it by this many pixels with each frame. */
const SCROLL_EDGE = 64;
const SCROLL_STEP = 8;

interface Point {
  x: number;
  y: number;
}

interface PointerDrag<Dragged, Target> {
  /** What is on its way with the pointer. */
  dragged: Readonly<ShallowRef<Dragged | undefined>>;
  pointer: Readonly<ShallowRef<Point>>;
  /** Where it would go now. */
  target: Readonly<ShallowRef<Target | undefined>>;
  /** Call this on `pointerdown`. The press becomes a drag only when the pointer says so. */
  startDrag(event: PointerEvent, dragged: Dragged): void;
  /** Listen to `touchmove` around everything that can be dragged with this, so that a dragging finger does not scroll. */
  handleTouchMove(event: TouchEvent): void;
  /** The same for `contextmenu`, which a finger that holds still opens. */
  handleContextMenu(event: MouseEvent): void;
}

/**
 * Drags something with a mouse or a finger. Without a scroller, the page scrolls near the edges of the screen.
 * Escape ends the drag without a drop.
 */
export function usePointerDrag<Dragged, Target>(source: {
  findTarget: (point: Point, dragged: Dragged) => Target | undefined;
  onDrop: (dragged: Dragged, target: Target) => void;
  readScroller?: () => HTMLElement | null | undefined;
  /** How much of the left side of the scroller is covered by what stays in sight, in pixels. */
  readCoveredWidth?: () => number;
  /** Scrolls whatever is near the pointer, in place of the scroller. It is called with each frame of a drag. */
  scrollNear?: (point: Point) => void;
}): PointerDrag<Dragged, Target> {
  const dragged = shallowRef<Dragged>();
  const pointer = shallowRef<Point>({ x: 0, y: 0 });
  const target = shallowRef<Target>();

  let press: { what: Dragged; pointerId: number; isMouse: boolean; start: Point } | undefined;
  let listeners: AbortController | undefined;
  let hold: ReturnType<typeof setTimeout> | undefined;
  let frame: number | undefined;

  function startDrag(event: PointerEvent, what: Dragged): void {
    // With Ctrl, the press opens the menu on an Apple device.
    if (event.button !== 0 || event.ctrlKey || !event.isPrimary) return;
    finish();
    const { pointerId, clientX: x, clientY: y } = event;
    press = { what, pointerId, isMouse: event.pointerType === "mouse", start: { x, y } };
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
    dragged.value = press?.what;
    updateTarget();
    frame = requestAnimationFrame(scrollWithDrag);
  }

  function handleMove({ pointerId, clientX: x, clientY: y }: PointerEvent): void {
    if (!press || pointerId !== press.pointerId) return;
    pointer.value = { x, y };
    if (dragged.value !== undefined) return updateTarget();
    const distance = Math.hypot(x - press.start.x, y - press.start.y);
    if (press.isMouse && distance > MOUSE_START_DISTANCE) begin();
    else if (!press.isMouse && distance > TOUCH_SLIP_DISTANCE) finish();
  }

  function handleRelease({ pointerId }: PointerEvent): void {
    if (pointerId !== press?.pointerId) return;
    const what = dragged.value;
    // The page may have changed since the pointer moved last.
    updateTarget();
    const { value: place } = target;
    finish();
    if (what === undefined) return;
    ignoreNextClick();
    if (place !== undefined) source.onDrop(what, place);
  }

  function handleKey(event: KeyboardEvent): void {
    if (dragged.value === undefined || event.key !== "Escape") return;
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

  function updateTarget(): void {
    const { value: what } = dragged;
    target.value = what === undefined ? undefined : source.findTarget(pointer.value, what);
  }

  function scrollWithDrag(): void {
    (source.scrollNear ?? scrollNearEdge)(pointer.value);
    updateTarget();
    frame = requestAnimationFrame(scrollWithDrag);
  }

  function scrollNearEdge({ x, y }: Point): void {
    const scroller = source.readScroller?.();
    const { top, bottom, left, right } = scroller?.getBoundingClientRect() ?? {
      top: 0,
      bottom: window.innerHeight,
      left: 0,
      right: window.innerWidth,
    };
    const start = left + (scroller ? (source.readCoveredWidth?.() ?? 0) : 0);
    (scroller ?? window).scrollBy({
      left: findScrollStep(x, start, right),
      top: findScrollStep(y, top, bottom),
      behavior: "instant",
    });
  }

  onScopeDispose(finish);

  return {
    dragged,
    pointer,
    target,
    startDrag,
    handleTouchMove(event) {
      if (dragged.value !== undefined && event.cancelable) event.preventDefault();
    },
    handleContextMenu(event) {
      if (dragged.value !== undefined || (press && !press.isMouse)) event.preventDefault();
    },
  };
}

/** How far to scroll with the pointer at `position` between two edges: by `step`, within `edge` of one. */
export function findScrollStep(
  position: number,
  start: number,
  end: number,
  { edge, step } = { edge: SCROLL_EDGE, step: SCROLL_STEP },
): number {
  if (position < start + edge) return -step;
  return position > end - edge ? step : 0;
}
