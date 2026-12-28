import { useVirtualizer } from "@tanstack/vue-virtual";
import { useElementSize, useEventListener } from "@vueuse/core";

import type { ShownRange } from "~/composables/useWorkItemGridWindow";
import type { DaySpan } from "~/utils/civilDays";
import type { BarPlace, ChartRow, ChartScale, Stretch, TimeChartControl } from "~/utils/timeChart";

export interface ChartSizes {
  /** The names of the rows stand beside the days, or above the bars of each row on a narrow screen. */
  isStacked: boolean;
  nameWidth: number;
  nameHeight: number;
  dayWidth: number;
  /** Of all days together. */
  daysWidth: number;
  /** Of all rows together. */
  rowsHeight: number;
  /** Of the part of the chart in sight. */
  visibleWidth: number;
}

interface TimeChartWindow<Row> extends Pick<
  TimeChartControl,
  "revealBar" | "centerDay" | "findDay"
> {
  /** The rows near the screen, and those that stay on the page. */
  shownRows: ComputedRef<{ row: Row; index: number; top: number; height: number }[]>;
  /** The days near the screen. */
  shownDays: ComputedRef<DaySpan>;
  sizes: ComputedRef<ChartSizes>;
  /** By the key of the place. */
  barPlaces: ComputedRef<ReadonlyMap<string, BarPlace>>;
  /** Whether something of the stretch can be in sight, in pixels as in `BarPlace`. */
  isNear(stretch: { left: number; right: number; top: number; bottom: number }): boolean;
}

export const AXIS_HEIGHT = 48;
/** The line of a row that says something about each column. */
export const COLUMN_TEXTS_HEIGHT = 28;
export const ROW_PADDING = 4;
const MOUSE_SIZES = { lane: 28, heading: 32 };
const TOUCH_SIZES = { lane: 48, heading: 44 };
/** Room for the title and the dates above the bar, and for a button that a finger hits. */
const STACKED_NAME_HEIGHT = 52;
const NAME_WIDTH = 300;
const MOST_NAME_SHARE = 0.4;
const ROW_OVERSCAN = 6;
/** The days on the page follow the scrolling in steps of this many pixels, with one more step on each side. */
const DAYS_STEP = 400;

/**
 * Which rows and days of a chart over time are on the page, and where. `frame` scrolls in both directions. The
 * days fill it even if that makes them wider than their scale needs.
 */
export function useTimeChartWindow<Row extends ChartRow>(
  frame: Readonly<Ref<HTMLElement | null>>,
  source: {
    readRows: () => readonly Row[];
    readRange: () => DaySpan;
    readScale: () => ChartScale;
    /** The days that a bar has at the moment, which can be others than the stored ones. */
    readSpan: (bar: Row["bars"][number]) => DaySpan | undefined;
    /** The keys of the places that stay on the page wherever the user scrolls. */
    readKeptPlaces: () => readonly (string | undefined)[];
  },
): TimeChartWindow<Row> {
  const hasRoom = useHasSidebar();
  const hasLargeTargets = useHasLargeTargets();
  const { width: visibleWidth } = useElementSize(frame);
  const heights = computed(() => (hasLargeTargets.value ? TOUCH_SIZES : MOUSE_SIZES));

  const lines = computed(() => {
    const nameHeight = hasRoom.value ? 0 : STACKED_NAME_HEIGHT;
    let top = 0;
    return source.readRows().map((row, index) => {
      const texts = row.hasColumnTexts ? COLUMN_TEXTS_HEIGHT : 0;
      const bars = nameHeight + texts + row.laneCount * heights.value.lane + 2 * ROW_PADDING;
      const height = row.kind === "heading" ? heights.value.heading : bars;
      const line = { row, index, top, height };
      top += height;
      return line;
    });
  });

  const sizes = computed((): ChartSizes => {
    const isStacked = !hasRoom.value;
    const nameWidth = isStacked
      ? 0
      : Math.round(Math.min(NAME_WIDTH, visibleWidth.value * MOST_NAME_SHARE));
    const { first, last: end } = source.readRange();
    const dayCount = countDays(first, end) + 1;
    const room = (visibleWidth.value - nameWidth) / dayCount;
    const dayWidth = Math.max(source.readScale().dayWidth, room);
    const last = lines.value.at(-1);
    return {
      isStacked,
      nameWidth,
      nameHeight: isStacked ? STACKED_NAME_HEIGHT : 0,
      dayWidth,
      daysWidth: dayCount * dayWidth,
      rowsHeight: last ? last.top + last.height : 0,
      visibleWidth: visibleWidth.value,
    };
  });

  const barPlaces = computed(() => {
    const { dayWidth, nameHeight } = sizes.value;
    const range = source.readRange();
    const { lane } = heights.value;
    const leastWidth = findLeastBarWidth(hasLargeTargets.value);
    const places = new Map<string, BarPlace>();
    for (const { row, top } of lines.value) {
      const barsTop = top + nameHeight + (row.hasColumnTexts ? COLUMN_TEXTS_HEIGHT : 0);
      const own: { bar: Row["bars"][number]; place: Omit<BarPlace, "room"> }[] = [];
      for (const bar of row.bars) {
        const span = source.readSpan(bar);
        if (!span || !hasCommonDay(span, range)) continue;
        const { startDate, dueDate } = bar.item;
        const isMark = !(startDate && dueDate) && span.first === span.last;
        const { left, right } = placeDays(span, range, dayWidth);
        const middle = (left + right) / 2;
        const reach = Math.max(leastWidth, right - left) / 2;
        const place = {
          left: isMark ? middle - MARK_SIZE / 2 : left,
          right: isMark ? middle + MARK_SIZE / 2 : right,
          target: isMark
            ? { left: middle - leastWidth / 2, right: middle + leastWidth / 2 }
            : { left: middle - reach, right: middle + reach },
          top: barsTop + ROW_PADDING + bar.lane * lane + 2,
          height: lane - 4,
          isMark,
          isContinued: span.first < range.first,
          goesOn: span.last > range.last,
        };
        own.push({ bar, place });
      }
      for (const { bar, place } of own) {
        const beside = own.flatMap((other) =>
          other.bar !== bar && other.bar.lane === bar.lane ? other.place.target : [],
        );
        places.set(bar.placeKey, { ...place, room: findRoom(place.target, beside) });
      }
    }
    return places;
  });

  const virtualizer = useVirtualizer(
    computed(() => {
      const { value: all } = lines;
      const kept = new Set(source.readKeptPlaces());
      return {
        count: all.length,
        getScrollElement: () => frame.value,
        getItemKey: (index: number) => all[index]?.row.key ?? index,
        estimateSize: (index: number) => all[index]?.height ?? 0,
        overscan: ROW_OVERSCAN,
        rangeExtractor: (range: ShownRange) =>
          listShownIndexes(
            range,
            all.flatMap(({ row }, index) =>
              row.bars.some(({ placeKey }) => kept.has(placeKey)) ? index : [],
            ),
          ),
      };
    }),
  );
  // It remembers the heights that it asked for first.
  watch([lines, heights], () => virtualizer.value.measure());

  const scrolledSteps = ref(0);
  function followScroll(): void {
    scrolledSteps.value = Math.floor((frame.value?.scrollLeft ?? 0) / DAYS_STEP);
  }
  useEventListener(frame, "scroll", followScroll, { passive: true });
  watch(sizes, followScroll, { flush: "post" });
  const near = computed(() => ({
    left: (scrolledSteps.value - 1) * DAYS_STEP,
    right: (scrolledSteps.value + 2) * DAYS_STEP + visibleWidth.value,
  }));

  return {
    shownRows: computed(() =>
      virtualizer.value.getVirtualItems().flatMap(({ index }) => lines.value[index] ?? []),
    ),
    shownDays: computed(() => {
      const { first, last } = source.readRange();
      const { dayWidth } = sizes.value;
      const start = addDays(first, Math.max(0, Math.floor(near.value.left / dayWidth)));
      const end = addDays(first, Math.ceil(near.value.right / dayWidth));
      return { first: start, last: end < last ? end : last };
    }),
    sizes,
    barPlaces,
    isNear({ left, right, top, bottom }) {
      const items = virtualizer.value.getVirtualItems();
      const first = lines.value[items[0]?.index ?? 0];
      const last = lines.value[items.at(-1)?.index ?? 0];
      if (!first || !last || right < near.value.left || left > near.value.right) return false;
      return bottom >= first.top && top <= last.top + last.height;
    },
    revealBar(placeKey) {
      const { value: element } = frame;
      const place = barPlaces.value.get(placeKey);
      const line = lines.value.find(({ row }) => row.bars.some((bar) => bar.placeKey === placeKey));
      if (!element || !line) return;
      const height = element.clientHeight - AXIS_HEIGHT;
      // Of a row that is higher than the chart, only the bar itself matters.
      const stretch = place && line.height > height ? place : line;
      element.scrollTop = findNearestOffset(element.scrollTop, stretch.top, stretch.height, height);
      if (!place) return;
      const width = element.clientWidth - sizes.value.nameWidth;
      const length = place.right - place.left;
      element.scrollLeft = findNearestOffset(element.scrollLeft, place.left, length, width);
    },
    centerDay(day) {
      const { value: element } = frame;
      const range = source.readRange();
      if (!element || !isInSpan(day, range)) return;
      const { nameWidth, dayWidth } = sizes.value;
      const middle = (countDays(range.first, day) + 0.5) * dayWidth;
      element.scrollLeft = middle - (element.clientWidth - nameWidth) / 2;
    },
    findDay({ x, y }, isOutsideAllowed) {
      const { value: element } = frame;
      if (!element) return undefined;
      const box = element.getBoundingClientRect();
      const { nameWidth, dayWidth, daysWidth } = sizes.value;
      const start = box.left + nameWidth;
      if (y < box.top || y > box.bottom) return undefined;
      if (!isOutsideAllowed && (x < start || x > box.right)) return undefined;
      const visibleX = Math.min(Math.max(x, start), box.right - 1);
      const offset = Math.min(visibleX - start + element.scrollLeft, daysWidth - 1);
      return addDays(source.readRange().first, Math.floor(offset / dayWidth));
    },
  };
}

/** How much is free on each side of a bar, of which it shares what is before another one. */
function findRoom(
  { left, right }: Stretch,
  beside: readonly Stretch[],
): { before: number; after: number } {
  const before = beside.filter((other) => other.left < left).map((other) => left - other.right);
  const after = beside.filter((other) => other.left >= left).map((other) => other.left - right);
  return {
    // The names cover what is before the first day. After the last one, the chart scrolls further.
    before: Math.min(left, ...before.map((gap) => gap / 2)),
    after: Math.min(...after.map((gap) => gap / 2)),
  };
}

/** The nearest scroll offset with the stretch in sight, or with its start when it is too long. */
function findNearestOffset(current: number, start: number, size: number, visible: number): number {
  if (start < current || size > visible) return start;
  return Math.max(current, start + size - visible);
}
