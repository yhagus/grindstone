/** How far a mouse moves before a press on a line becomes a drag, in pixels. */
const MOUSE_START_DISTANCE = 6;
/** A finger holds still for this long to drag. Moving it earlier scrolls. */
const TOUCH_HOLD_MS = 350;
const TOUCH_SLIP_DISTANCE = 8;
/** Near an edge of what scrolls, the drag scrolls it by this many pixels with each frame. */
const SCROLL_EDGE = 40;
const SCROLL_STEP = 8;
/** The browser reports a click right after the end of a drag. It must not open a page. */
const CLICK_WAIT_MS = 100;

interface Press {
  nodeId: string;
  pointerId: number;
  isMouse: boolean;
  x: number;
  y: number;
}

interface DropMark extends DropTarget {
  rowId: string;
}

interface TreeDrag {
  /** The folder or list on its way with the pointer. */
  dragged: ComputedRef<ReachedNode | undefined>;
  pointer: Readonly<Ref<{ x: number; y: number }>>;
  /** The line where it would go now. */
  mark: Readonly<Ref<DropMark | undefined>>;
  /** Listen to `pointerdown` on a line with this. It becomes a drag only when the pointer says so. */
  startDrag(event: PointerEvent, nodeId: string): void;
  /** Listen to `touchmove` on the list with this, so that a finger that drags does not scroll. */
  handleTouchMove(event: TouchEvent): void;
}

/**
 * Drags a folder or list to another place in `list`, with a mouse or a finger. Each line of the list has
 * the ID of its row in `data-tree-line`. Escape ends the drag without a change.
 */
export function useTreeDrag(
  list: Readonly<Ref<HTMLElement | null>>,
  rows: Readonly<Ref<TreeRow[]>>,
  onDrop: (nodeId: string, place: TreePlace) => void,
): TreeDrag {
  const { tree } = useWorkspaceTree();
  const { isMoving } = useTreeMoves();

  const draggedId = ref<string>();
  const pointer = shallowRef({ x: 0, y: 0 });
  const mark = shallowRef<DropMark>();

  let press: Press | undefined;
  let listeners: AbortController | undefined;
  let hold: ReturnType<typeof setTimeout> | undefined;
  let frame: number | undefined;

  function findNode(id: string | undefined): ReachedNode | undefined {
    const entry = id ? tree.value?.find(id) : undefined;
    return entry && isReachedNode(entry) ? entry : undefined;
  }

  function startDrag(event: PointerEvent, nodeId: string): void {
    // With Ctrl, the press opens the menu on an Apple device.
    if (event.button !== 0 || event.ctrlKey || !event.isPrimary || isMoving.value) return;
    const node = findNode(nodeId);
    if (!tree.value || !node || !isMovable(tree.value, node)) return;

    finish();
    const { pointerId, clientX: x, clientY: y } = event;
    press = { nodeId, pointerId, isMouse: event.pointerType === "mouse", x, y };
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
    draggedId.value = press?.nodeId;
    updateMark();
    frame = requestAnimationFrame(scrollNearEdge);
  }

  function handleMove({ pointerId, clientX: x, clientY: y }: PointerEvent): void {
    if (!press || pointerId !== press.pointerId) return;
    pointer.value = { x, y };
    if (draggedId.value) {
      updateMark();
      return;
    }
    const distance = Math.hypot(x - press.x, y - press.y);
    if (press.isMouse && distance > MOUSE_START_DISTANCE) begin();
    else if (!press.isMouse && distance > TOUCH_SLIP_DISTANCE) finish();
  }

  function handleRelease({ pointerId }: PointerEvent): void {
    if (pointerId !== press?.pointerId) return;
    const nodeId = draggedId.value;
    // The tree may have changed since the pointer moved last.
    if (nodeId) updateMark();
    const place = mark.value?.place;
    finish();
    if (!nodeId) return;
    ignoreNextClick();
    if (place) onDrop(nodeId, place);
  }

  function handleKey(event: KeyboardEvent): void {
    if (!draggedId.value || event.key !== "Escape") return;
    // Nothing else closes, such as the drawer that holds the tree.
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

  function updateMark(): void {
    mark.value = findMark();
  }

  function findMark(): DropMark | undefined {
    const node = findNode(draggedId.value);
    const { x, y } = pointer.value;
    const line = document.elementFromPoint(x, y)?.closest<HTMLElement>("[data-tree-line]");
    if (!tree.value || !node || !line || !list.value?.contains(line)) return undefined;
    const row = rows.value.find(({ id }) => id === line.dataset.treeLine);
    if (!row) return undefined;

    if (!row.entry) {
      // A note or feature stands for the branch that it is in.
      const place = { containerId: row.parentId ?? "" };
      const isOpen = isOpenPlace(tree.value, node, place);
      return isOpen ? { rowId: row.id, side: "into", place } : undefined;
    }
    const { top, height } = line.getBoundingClientRect();
    const isExpanded = row.isExpanded ?? false;
    const target = findDropTarget(tree.value, node, row.entry, isExpanded, (y - top) / height);
    return target && { rowId: row.id, ...target };
  }

  function scrollNearEdge(): void {
    const scroller = list.value && findScroller(list.value);
    if (scroller) {
      const { top, bottom } = scroller.getBoundingClientRect();
      const { y } = pointer.value;
      if (y < top + SCROLL_EDGE) scroller.scrollBy(0, -SCROLL_STEP);
      else if (y > bottom - SCROLL_EDGE) scroller.scrollBy(0, SCROLL_STEP);
      updateMark();
    }
    frame = requestAnimationFrame(scrollNearEdge);
  }

  onScopeDispose(finish);

  return {
    dragged: computed(() => findNode(draggedId.value)),
    pointer,
    mark,
    startDrag,
    handleTouchMove(event) {
      if (draggedId.value && event.cancelable) event.preventDefault();
    },
  };
}

function ignoreNextClick(): void {
  const wait = new AbortController();
  window.addEventListener(
    "click",
    (event) => {
      event.preventDefault();
      event.stopPropagation();
    },
    { capture: true, once: true, signal: wait.signal },
  );
  setTimeout(() => wait.abort(), CLICK_WAIT_MS);
}

/** The closest element around `element` that scrolls up and down. */
function findScroller(element: HTMLElement): HTMLElement | undefined {
  let ancestor = element.parentElement;
  while (ancestor) {
    if (/auto|scroll/.test(getComputedStyle(ancestor).overflowY)) return ancestor;
    ancestor = ancestor.parentElement;
  }
  return undefined;
}
