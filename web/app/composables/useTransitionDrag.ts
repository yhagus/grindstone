/** How far the pointer moves before a press on a status becomes a drag, in pixels. */
const START_DISTANCE = 6;
/** Near an edge of the frame, the drag scrolls it by this many pixels with each animation frame. */
const SCROLL_EDGE = 40;
const SCROLL_STEP = 8;

interface Point {
  x: number;
  y: number;
}

interface Press extends Point {
  statusId: string;
  pointerId: number;
}

interface TransitionDrag {
  /** The status where the line starts, while the user draws one. */
  fromId: Readonly<Ref<string | undefined>>;
  /** The other status below the pointer, where the line would end now. */
  toId: Readonly<Ref<string | undefined>>;
  /** Where the pointer is, in the units of the drawing. */
  pointer: Readonly<Ref<Point>>;
  /**
   * Listen to `pointerdown` on a status with this. A finger draws only from the handle, because it scrolls
   * the frame everywhere else.
   */
  startDrag(event: PointerEvent, statusId: string, isHandle: boolean): void;
  /** Listen to `touchmove` on the drawing with this, so that a finger that draws does not scroll. */
  handleTouchMove(event: TouchEvent): void;
}

/**
 * Draws a line from one status in `drawing` to another, with a mouse or a finger. Each status there has its
 * ID in `data-status`. Escape ends the drag without a change. `frame` is what scrolls around the drawing.
 */
export function useTransitionDrag(
  drawing: Readonly<Ref<SVGSVGElement | null>>,
  frame: Readonly<Ref<HTMLElement | null>>,
  onDraw: (ends: TransitionEnds) => void,
): TransitionDrag {
  const fromId = ref<string>();
  const toId = ref<string>();
  const pointer = shallowRef<Point>({ x: 0, y: 0 });

  /** Where the pointer is in the window. */
  let position: Point = { x: 0, y: 0 };
  let press: Press | undefined;
  let listeners: AbortController | undefined;
  let animationFrame: number | undefined;

  function startDrag(event: PointerEvent, statusId: string, isHandle: boolean): void {
    // With Ctrl, the press opens the menu on an Apple device.
    if (event.button !== 0 || event.ctrlKey || !event.isPrimary) return;
    if (event.pointerType !== "mouse" && !isHandle) return;

    finish();
    const { pointerId, clientX: x, clientY: y } = event;
    press = { statusId, pointerId, x, y };
    listeners = new AbortController();
    const { signal } = listeners;
    window.addEventListener("pointermove", handleMove, { signal });
    window.addEventListener("pointerup", handleRelease, { signal });
    window.addEventListener("pointercancel", handleCancel, { signal });
    window.addEventListener("keydown", handleKey, { signal, capture: true });
  }

  function handleMove({ pointerId, clientX: x, clientY: y }: PointerEvent): void {
    if (!press || pointerId !== press.pointerId) return;
    position = { x, y };
    if (!fromId.value) {
      if (Math.hypot(x - press.x, y - press.y) <= START_DISTANCE) return;
      fromId.value = press.statusId;
      animationFrame = requestAnimationFrame(scrollNearEdge);
    }
    followPointer();
  }

  function handleRelease({ pointerId }: PointerEvent): void {
    if (pointerId !== press?.pointerId) return;
    // The frame may have scrolled since the pointer moved last.
    if (fromId.value) followPointer();
    const fromStatusId = fromId.value;
    const toStatusId = toId.value;
    finish();
    if (fromStatusId && toStatusId) onDraw({ fromStatusId, toStatusId });
  }

  function handleCancel({ pointerId }: PointerEvent): void {
    if (pointerId === press?.pointerId) finish();
  }

  function handleKey(event: KeyboardEvent): void {
    if (!fromId.value || event.key !== "Escape") return;
    // Nothing else on the page answers to the key.
    event.preventDefault();
    event.stopPropagation();
    finish();
  }

  function finish(): void {
    if (animationFrame !== undefined) cancelAnimationFrame(animationFrame);
    listeners?.abort();
    press = undefined;
    fromId.value = undefined;
    toId.value = undefined;
  }

  function followPointer(): void {
    const { x, y } = position;
    const matrix = drawing.value?.getScreenCTM();
    if (matrix) pointer.value = new DOMPoint(x, y).matrixTransform(matrix.inverse());

    const status = document.elementFromPoint(x, y)?.closest<SVGElement>("[data-status]");
    const statusId = drawing.value?.contains(status ?? null) ? status?.dataset.status : undefined;
    toId.value = statusId === fromId.value ? undefined : statusId;
  }

  function scrollNearEdge(): void {
    if (frame.value) {
      const { top, bottom } = frame.value.getBoundingClientRect();
      // Part of the frame can be outside the window, where no pointer gets.
      if (position.y < Math.max(top, 0) + SCROLL_EDGE) frame.value.scrollBy(0, -SCROLL_STEP);
      else if (position.y > Math.min(bottom, window.innerHeight) - SCROLL_EDGE) {
        frame.value.scrollBy(0, SCROLL_STEP);
      }
      followPointer();
    }
    animationFrame = requestAnimationFrame(scrollNearEdge);
  }

  onScopeDispose(finish);

  return {
    fromId,
    toId,
    pointer,
    startDrag,
    handleTouchMove(event) {
      if (press && event.cancelable) event.preventDefault();
    },
  };
}
