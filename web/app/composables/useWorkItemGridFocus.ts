/** A cell of the grid, by the key of its row and its column. A heading has only one cell. */
export interface GridCell {
  rowKey: string;
  column: string;
}

interface GridFocus {
  /** The cell where Tab enters the grid. */
  active: ComputedRef<GridCell>;
  /** Listen to `focusin` on the grid with this. */
  followFocus(event: FocusEvent): void;
  /** Listen to `keydown` on the grid with this. */
  handleKey(event: KeyboardEvent): Promise<void>;
  /** Scrolls to the cell and moves the focus there. */
  focusCell(cell: GridCell): Promise<void>;
}

/**
 * Moves through the cells of a grid with the keys of the ARIA grid pattern. Only the active cell is a stop for
 * Tab, so that Tab leaves the grid. The focus goes to the control in a cell, or to the cell without one. Each
 * row has its key in `data-row`, and each cell its column in `data-column`.
 */
export function useWorkItemGridFocus(
  frame: Readonly<Ref<HTMLElement | null>>,
  source: {
    readEntries: () => readonly GridEntry[];
    /** From left to right, with those that stay in sight. */
    readColumns: () => readonly string[];
    reveal: (rowKey: string, column: string) => void;
    countRowsInSight: () => number;
    /** Loads what follows in a group. */
    loadMore: (groupValue: string) => Promise<void>;
    /** Puts the column in the place of its neighbour. */
    moveColumn: (column: string, step: -1 | 1) => void;
  },
): GridFocus {
  const chosen = shallowRef<GridCell>();
  /** Where the active row is, or was before it was gone. */
  let lastIndex = 0;

  const rowKeys = computed(() => [
    HEADER_ROW,
    ...source.readEntries().flatMap(({ kind, key }) => (kind === "end" ? [] : key)),
  ]);
  const active = computed((): GridCell => {
    const { rowKey, column = TITLE_COLUMN } = chosen.value ?? {};
    const columns = source.readColumns();
    const keys = rowKeys.value;
    const firstItem = source.readEntries().find(({ kind }) => kind === "row")?.key;
    const nearest = keys[Math.min(lastIndex, keys.length - 1)];
    return {
      rowKey:
        rowKey !== undefined && keys.includes(rowKey)
          ? rowKey
          : ((rowKey === undefined ? firstItem : nearest) ?? HEADER_ROW),
      column: columns.includes(column) ? column : TITLE_COLUMN,
    };
  });

  function activate(cell: GridCell): void {
    chosen.value = cell;
    lastIndex = Math.max(0, rowKeys.value.indexOf(cell.rowKey));
  }

  function findTarget({ rowKey, column }: GridCell): HTMLElement | null | undefined {
    const row = frame.value?.querySelector(`[data-row="${CSS.escape(rowKey)}"]`);
    const cell =
      row?.querySelector<HTMLElement>(`[data-column="${CSS.escape(column)}"]`) ??
      row?.querySelector<HTMLElement>("[data-column]");
    return cell?.querySelector<HTMLElement>("a[href], button:not(:disabled)") ?? cell;
  }

  async function focusCell(cell: GridCell): Promise<void> {
    activate(cell);
    // The active row and column are always on the page.
    await nextTick();
    source.reveal(cell.rowKey, cell.column);
    await nextTick();
    const target = findTarget(cell);
    target?.focus({ preventScroll: true });
    // The grid itself can be partly out of sight.
    target?.scrollIntoView({ block: "nearest", inline: "nearest", behavior: "instant" });
  }

  /** Goes down by `count` rows. Where the loaded part of a group ends, it loads the rest first. */
  async function goDown(count: number): Promise<void> {
    const entries = source.readEntries();
    const index = entries.findIndex(({ key }) => key === active.value.rowKey);
    const following = entries[index + 1];
    if (following?.kind === "end") {
      await source.loadMore(following.group.value);
      await nextTick();
    }
    // Each press while it loaded counts, so this starts from where the one before went.
    const { rowKey, column } = active.value;
    const keys = rowKeys.value;
    const next = keys[Math.min(keys.indexOf(rowKey) + count, keys.length - 1)] ?? rowKey;
    await focusCell({ rowKey: next, column });
  }

  /** What a key does in the grid, or `undefined` when the grid has no use for it. */
  function findMove({ key, ctrlKey, shiftKey }: KeyboardEvent): (() => unknown) | undefined {
    const { rowKey, column } = active.value;
    const columns = source.readColumns();
    const keys = rowKeys.value;
    const columnIndex = columns.indexOf(column);

    function goToColumn(index: number): Promise<void> {
      const next = columns[Math.min(Math.max(index, 0), columns.length - 1)] ?? column;
      return focusCell({ rowKey, column: next });
    }
    function goUp(count: number): Promise<void> {
      const next = keys[Math.max(keys.indexOf(rowKey) - count, 0)] ?? rowKey;
      return focusCell({ rowKey: next, column });
    }

    if (shiftKey) {
      if (rowKey !== HEADER_ROW || (key !== "ArrowLeft" && key !== "ArrowRight")) return undefined;
      return () => source.moveColumn(column, key === "ArrowLeft" ? -1 : 1);
    }
    if (ctrlKey) {
      if (key === "Home") {
        return () => focusCell({ rowKey: keys[0] ?? rowKey, column: columns[0] ?? column });
      }
      if (key === "End") {
        return () => focusCell({ rowKey: keys.at(-1) ?? rowKey, column: columns.at(-1) ?? column });
      }
      return undefined;
    }
    switch (key) {
      case "ArrowDown":
        return () => goDown(1);
      case "ArrowUp":
        return () => goUp(1);
      case "ArrowLeft":
        return () => goToColumn(columnIndex - 1);
      case "ArrowRight":
        return () => goToColumn(columnIndex + 1);
      case "Home":
        return () => goToColumn(0);
      case "End":
        return () => goToColumn(columns.length - 1);
      case "PageDown":
        return () => goDown(source.countRowsInSight());
      case "PageUp":
        return () => goUp(source.countRowsInSight());
      default:
        return undefined;
    }
  }

  // The browser takes the focus from a row or column that gets another place, or is gone.
  watch([rowKeys, source.readColumns], async () => {
    const { activeElement } = document;
    if (!(activeElement instanceof HTMLElement) || !frame.value?.contains(activeElement)) return;
    await nextTick();
    if (document.activeElement !== document.body) return;
    if (activeElement.isConnected) activeElement.focus({ preventScroll: true });
    else await focusCell(active.value);
  });

  return {
    active,
    followFocus({ target }) {
      if (!(target instanceof Element)) return;
      const rowKey = target.closest<HTMLElement>("[data-row]")?.dataset.row;
      const column = target.closest<HTMLElement>("[data-column]")?.dataset.column;
      // A heading keeps the column for the rows below it.
      if (rowKey) activate({ rowKey, column: column || active.value.column });
    },
    async handleKey(event) {
      if (event.altKey || event.metaKey) return;
      const move = findMove(event);
      if (!move) return;
      event.preventDefault();
      await move();
    },
    focusCell,
  };
}
