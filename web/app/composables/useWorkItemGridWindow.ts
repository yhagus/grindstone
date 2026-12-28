import { useVirtualizer } from "@tanstack/vue-virtual";
import { useElementSize, useMediaQuery } from "@vueuse/core";

interface GridWindow {
  /** The lines near the screen, and those that stay on the page. */
  shownEntries: ComputedRef<(GridEntry & { top: number })[]>;
  /** The same for the columns that scroll sideways. */
  shownColumns: ComputedRef<GridColumn[]>;
  /** In pixels, for the styles of the grid. */
  sizes: ComputedRef<GridSizes>;
  /** How many rows are in sight at once. */
  countRowsInSight(): number;
  /** Scrolls the grid as far as a cell needs. The row and column with the names are always in sight. */
  reveal(rowKey: string, column: string): void;
}

export interface GridSizes {
  header: number;
  row: number;
  choice: number;
  title: number;
  /** Of all columns together. */
  width: number;
  /** Of all lines together, without the names of the columns. */
  height: number;
  /** Of the part in sight. */
  visibleWidth: number;
}

const END_HEIGHT = 40;
/** Room for the reason and the button of `<LoadFailure>`. */
const FAILURE_HEIGHT = 112;
/** With a mouse. Fingers need larger controls, and the key then stands above the title. */
const COMPACT_SIZES = { header: 32, row: 36, choice: 36 };
const TOUCH_SIZES = { header: 44, row: 56, choice: 44 };
const LEAST_TITLE_WIDTH = 148;
const MOST_TITLE_SHARE = 0.4;
const USUAL_TITLE_WIDTH = 320;
/** How many lines and columns beside the screen are on the page. */
const ROW_OVERSCAN = 8;
const COLUMN_OVERSCAN = 2;

/**
 * Which part of the grid is on the page, and where. `frame` scrolls in both directions. Lines that come or go
 * above the part in sight leave it where it is.
 */
export function useWorkItemGridWindow(
  frame: Readonly<Ref<HTMLElement | null>>,
  source: {
    readEntries: () => readonly GridEntry[];
    readProperties: () => readonly string[];
    readKind: (property: string) => QueryField["kind"] | undefined;
    /** The keys of the lines, and the columns, that stay on the page wherever the user scrolls. */
    readKeptRows: () => readonly (string | undefined)[];
    readKeptColumn: () => string;
    /** The line that stays where it is on the screen, rather than the first one in sight. */
    readHeldRow: () => string | undefined;
  },
): GridWindow {
  const hasLargeTargets = useMediaQuery("(width < 48rem), (pointer: coarse)");
  const { width: visibleWidth, height: visibleHeight } = useElementSize(frame);

  const columns = computed(() => {
    let left = 0;
    return source.readProperties().map((property, index): GridColumn => {
      const width = findColumnWidth(property, source.readKind(property));
      const column = { property, columnNumber: index + 3, left, width };
      left += width;
      return column;
    });
  });
  const lines = computed(() => {
    const base = hasLargeTargets.value ? TOUCH_SIZES : COMPACT_SIZES;
    let top = 0;
    return source.readEntries().map((entry) => {
      const height = findHeight(entry, base.row);
      const line = { ...entry, top, height };
      top += height;
      return line;
    });
  });
  const topsByKey = computed(() => new Map(lines.value.map(({ key, top }) => [key, top])));

  const sizes = computed((): GridSizes => {
    const base = hasLargeTargets.value ? TOUCH_SIZES : COMPACT_SIZES;
    const last = columns.value.at(-1);
    const scrolled = last ? last.left + last.width : 0;
    const share = Math.max(LEAST_TITLE_WIDTH, visibleWidth.value * MOST_TITLE_SHARE);
    // It takes the room that the other columns leave.
    const title = Math.max(
      Math.min(USUAL_TITLE_WIDTH, share),
      visibleWidth.value - base.choice - scrolled,
    );
    const lastLine = lines.value.at(-1);
    return {
      ...base,
      title,
      width: base.choice + title + scrolled,
      height: lastLine ? lastLine.top + lastLine.height : 0,
      visibleWidth: visibleWidth.value,
    };
  });

  const rowWindow = useVirtualizer(
    computed(() => {
      const { value: all } = lines;
      const kept = source.readKeptRows();
      return {
        count: all.length,
        getScrollElement: () => frame.value,
        getItemKey: (index: number) => all[index]?.key ?? index,
        estimateSize: (index: number) => all[index]?.height ?? 0,
        overscan: ROW_OVERSCAN,
        rangeExtractor: (range: ShownRange) =>
          listShownIndexes(
            range,
            all.flatMap(({ key }, index) => (kept.includes(key) ? index : [])),
          ),
      };
    }),
  );
  const columnWindow = useVirtualizer(
    computed(() => {
      const { value: all } = columns;
      const keptColumn = source.readKeptColumn();
      return {
        horizontal: true,
        count: all.length,
        getScrollElement: () => frame.value,
        getItemKey: (index: number) => all[index]?.property ?? index,
        estimateSize: (index: number) => all[index]?.width ?? 0,
        overscan: COLUMN_OVERSCAN,
        rangeExtractor: (range: ShownRange) =>
          listShownIndexes(
            range,
            all.flatMap(({ property }, index) => (property === keptColumn ? index : [])),
          ),
      };
    }),
  );

  watch(topsByKey, async (now, before) => {
    const { value: element } = frame;
    const scrolled = element?.scrollTop ?? 0;
    // At the start, the user sees what comes first.
    if (!element || scrolled === 0) return;
    const end = scrolled + element.clientHeight;
    const inSight = [...before].flatMap(([key, top]) => (top >= scrolled && top < end ? key : []));
    const held = source.readHeldRow();
    const anchors = held !== undefined && inSight.includes(held) ? [held, ...inSight] : inSight;
    const anchor = anchors.find((key) => now.has(key));
    if (anchor === undefined) return;
    const distance = (now.get(anchor) ?? 0) - (before.get(anchor) ?? 0);
    if (distance === 0) return;
    await nextTick();
    element.scrollTop = scrolled + distance;
  });

  return {
    shownEntries: computed(() =>
      rowWindow.value.getVirtualItems().flatMap(({ index }) => lines.value[index] ?? []),
    ),
    shownColumns: computed(() =>
      columnWindow.value.getVirtualItems().flatMap(({ index }) => columns.value[index] ?? []),
    ),
    sizes,
    countRowsInSight() {
      const { header, row } = sizes.value;
      return Math.max(1, Math.floor((visibleHeight.value - header) / row));
    },
    reveal(rowKey, column) {
      const { value: element } = frame;
      if (!element) return;
      const { header, choice, title } = sizes.value;
      const line = lines.value.find(({ key }) => key === rowKey);
      if (line) {
        const visible = element.clientHeight - header;
        element.scrollTop = findOffset(element.scrollTop, line.top, line.height, visible);
      }
      const target = columns.value.find(({ property }) => property === column);
      if (target) {
        const visible = element.clientWidth - choice - title;
        element.scrollLeft = findOffset(element.scrollLeft, target.left, target.width, visible);
      }
    },
  };
}

/** The nearest scroll offset with the whole stretch in sight. */
function findOffset(current: number, start: number, size: number, visible: number): number {
  if (start < current) return start;
  return Math.max(current, Math.min(start, start + size - visible));
}

function findHeight(entry: GridEntry, rowHeight: number): number {
  switch (entry.kind) {
    case "row":
      return rowHeight;
    case "heading":
      return HEADING_HEIGHT;
    case "end":
      return entry.group.failure ? FAILURE_HEIGHT : END_HEIGHT;
  }
}

export interface ShownRange {
  startIndex: number;
  endIndex: number;
  overscan: number;
  count: number;
}

/** The range with what is near it, and those of `kept`, in their order. */
export function listShownIndexes(
  { startIndex, endIndex, overscan, count }: ShownRange,
  kept: readonly number[],
): number[] {
  const first = Math.max(0, startIndex - overscan);
  const last = Math.min(count - 1, endIndex + overscan);
  const near = Array.from({ length: Math.max(0, last - first + 1) }, (_, at) => first + at);
  return [...new Set([...near, ...kept])].toSorted((one, other) => one - other);
}
