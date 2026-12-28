/** How far a mouse moves before a press on a tab becomes a drag, in pixels. */
const MOUSE_START_DISTANCE = 6;
/** A finger holds still for this long to drag. Moving it earlier scrolls. */
const TOUCH_HOLD_MS = 350;
const TOUCH_SLIP_DISTANCE = 8;
/** Near an end of the row, the drag scrolls it by this many pixels with each frame. */
const SCROLL_EDGE = 32;
const SCROLL_STEP = 8;

interface Press {
  tabId: string;
  pointerId: number;
  isMouse: boolean;
  x: number;
  y: number;
}

/** The tab beside which the dragged one would go now. */
interface TabMark {
  tabId: string;
  side: "before" | "after";
}

interface TabDrag {
  draggedId: Readonly<Ref<string | undefined>>;
  mark: Readonly<Ref<TabMark | undefined>>;
  /** Listen to `pointerdown` on a tab with this. It becomes a drag only when the pointer says so. */
  startDrag(event: PointerEvent, tabId: string): void;
  /** Listen to `touchmove` on the row with this, so that a finger that drags does not scroll. */
  handleTouchMove(event: TouchEvent): void;
  /** Listen to `contextmenu` on the row with this. A finger that holds still opens no menu. */
  handleContextMenu(event: MouseEvent): void;
}

/**
 * Drags a tab, or a column, to another place in `row`, which scrolls sideways, with a mouse or a finger. Each has its ID
 * in `data-tab-id`. Escape ends the drag without a change.
 */
export function useTabDrag(
  row: Readonly<Ref<HTMLElement | null>>,
  onDrop: (tabId: string, place: TabMark) => void,
): TabDrag {
  const draggedId = ref<string>();
  const mark = shallowRef<TabMark>();

  let x = 0;
  let press: Press | undefined;
  let listeners: AbortController | undefined;
  let hold: ReturnType<typeof setTimeout> | undefined;
  let frame: number | undefined;

  function startDrag(event: PointerEvent, tabId: string): void {
    // With Ctrl, the press opens the menu on an Apple device.
    if (event.button !== 0 || event.ctrlKey || !event.isPrimary) return;
    finish();
    const { pointerId, clientX, clientY: y } = event;
    press = { tabId, pointerId, isMouse: event.pointerType === "mouse", x: clientX, y };
    x = clientX;
    listeners = new AbortController();
    const { signal } = listeners;
    window.addEventListener("pointermove", handleMove, { signal });
    window.addEventListener("pointerup", handleRelease, { signal });
    window.addEventListener("pointercancel", finish, { signal });
    window.addEventListener("keydown", handleKey, { signal, capture: true });
    if (!press.isMouse) hold = setTimeout(begin, TOUCH_HOLD_MS);
  }

  function begin(): void {
    draggedId.value = press?.tabId;
    mark.value = findMark();
    frame = requestAnimationFrame(scrollNearEnd);
  }

  function handleMove({ pointerId, clientX, clientY }: PointerEvent): void {
    if (pointerId !== press?.pointerId) return;
    x = clientX;
    if (draggedId.value) {
      mark.value = findMark();
      return;
    }
    const distance = Math.hypot(clientX - press.x, clientY - press.y);
    if (press.isMouse && distance > MOUSE_START_DISTANCE) begin();
    else if (!press.isMouse && distance > TOUCH_SLIP_DISTANCE) finish();
  }

  function handleRelease({ pointerId }: PointerEvent): void {
    if (pointerId !== press?.pointerId) return;
    const tabId = draggedId.value;
    const place = tabId ? findMark() : undefined;
    finish();
    if (!tabId) return;
    ignoreNextClick();
    if (place) onDrop(tabId, place);
  }

  function handleKey(event: KeyboardEvent): void {
    if (!draggedId.value || event.key !== "Escape") return;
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
    draggedId.value = undefined;
    mark.value = undefined;
  }

  /** The place whose edge is the nearest one, wherever the pointer is above or below the row. */
  function findMark(): TabMark | undefined {
    const tabs = [...(row.value?.querySelectorAll<HTMLElement>("[data-tab-id]") ?? [])];
    for (const tab of tabs) {
      const { left, width } = tab.getBoundingClientRect();
      if (x < left + width / 2) return toMark(tab, "before");
    }
    const last = tabs.at(-1);
    return last && toMark(last, "after");
  }

  function toMark(tab: HTMLElement, side: TabMark["side"]): TabMark | undefined {
    const { tabId } = tab.dataset;
    return tabId === undefined || tabId === draggedId.value ? undefined : { tabId, side };
  }

  function scrollNearEnd(): void {
    if (row.value) {
      const { left, right } = row.value.getBoundingClientRect();
      if (x < left + SCROLL_EDGE) row.value.scrollBy(-SCROLL_STEP, 0);
      else if (x > right - SCROLL_EDGE) row.value.scrollBy(SCROLL_STEP, 0);
      mark.value = findMark();
    }
    frame = requestAnimationFrame(scrollNearEnd);
  }

  onScopeDispose(finish);

  return {
    draggedId: readonly(draggedId),
    mark,
    startDrag,
    handleTouchMove(event) {
      if (draggedId.value && event.cancelable) event.preventDefault();
    },
    handleContextMenu(event) {
      if (press && !press.isMouse) event.preventDefault();
    },
  };
}
