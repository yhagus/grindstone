import type { DaySpan } from "./civilDays";
import { addDays, countDays, hasCommonDay } from "./civilDays";
import type { ChartBar, ChartRow, ChartScale } from "./timeChart";
import { toPlaceKey } from "./workItemLayouts";
import type { WorkItem } from "./workItems";
import { readDaySpan } from "./workItemSchedule";

/** How many work items there are in a period and in each part of it, among those that the user may view. */
export interface Allocation {
  /** In the whole period, also those that are not loaded. */
  total: number;
  /** By the first day of the part. Only the loaded ones, so `isComplete` says whether these are all. */
  inParts: ReadonlyMap<string, number>;
  isComplete: boolean;
}

/** Those with one value of the field that says whose work it is, or all of them, without bars. */
export interface TimelineRow<Resource> extends ChartRow {
  kind: "bars";
  resource: Resource | undefined;
  allocation: Allocation;
}

interface LoadedItems {
  items: readonly WorkItem[] | undefined;
  /** How many there are, also those that are not loaded. */
  count: number;
  hasMore: boolean;
}

function countAllocation(
  { items = [], count, hasMore }: LoadedItems,
  parts: readonly DaySpan[],
): Allocation {
  const spans = items.flatMap((item) => readDaySpan(item) ?? []);
  const inParts = parts.map((part): [string, number] => [
    part.first,
    spans.filter((span) => hasCommonDay(span, part)).length,
  ]);
  return { total: count, inParts: new Map(inParts), isComplete: !hasMore };
}

/** The days that the bar takes in its lane. A short one is wider than its days. */
function widenSpan({ first, last }: DaySpan, dayWidth: number, leastWidth: number): DaySpan {
  const missing = Math.max(0, leastWidth - (countDays(first, last) + 1) * dayWidth);
  const days = Math.ceil(missing / 2 / dayWidth);
  return { first: addDays(first, -days), last: addDays(last, days) };
}

/** Puts each work item into the first lane in which it has room, in the order of `items`. */
function layOutLanes(
  items: readonly WorkItem[],
  widen: (span: DaySpan) => DaySpan,
  toKey: (item: WorkItem) => string,
): ChartBar[] {
  const lanes: DaySpan[][] = [];
  return items.flatMap((item) => {
    const span = readDaySpan(item);
    if (!span) return [];
    const wanted = widen(span);
    const free = lanes.findIndex((taken) => !taken.some((other) => hasCommonDay(other, wanted)));
    const lane = free >= 0 ? free : lanes.length;
    lanes[lane] = [...(lanes[lane] ?? []), wanted];
    return { placeKey: toKey(item), item, lane };
  });
}

/**
 * A row for all work items together and one for each resource that has some. A work item with several resources
 * is in each of their rows, and counts once in `all`. No bar is narrower than `leastBarWidth`, in pixels.
 */
export function listTimelineRows<Resource extends LoadedItems & { value: string }>(
  resources: readonly Resource[],
  all: LoadedItems,
  parts: readonly DaySpan[],
  { dayWidth }: ChartScale,
  leastBarWidth: number,
): TimelineRow<Resource>[] {
  const used = resources.filter(({ count }) => count > 0);
  if (used.length === 0) return [];
  const widen = (span: DaySpan): DaySpan => widenSpan(span, dayWidth, leastBarWidth);
  return [
    {
      key: "all",
      kind: "bars",
      hasColumnTexts: true,
      laneCount: 0,
      bars: [],
      resource: undefined,
      allocation: countAllocation(all, parts),
    },
    ...used.map((resource): TimelineRow<Resource> => {
      const bars = layOutLanes(resource.items ?? [], widen, ({ id }) =>
        toPlaceKey(resource.value, id),
      );
      return {
        key: `resource ${resource.value}`,
        kind: "bars",
        hasColumnTexts: true,
        laneCount: Math.max(0, ...bars.map(({ lane }) => lane + 1)),
        bars,
        resource,
        allocation: countAllocation(resource, parts),
      };
    }),
  ];
}
