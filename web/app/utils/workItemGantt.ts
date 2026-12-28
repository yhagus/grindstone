import type { ChartLink, ChartRow } from "./timeChart";
import type { Dependency } from "./workItemDependencies";
import { toPlaceKey } from "./workItemLayouts";
import type { WorkItem } from "./workItems";
import { readDaySpan } from "./workItemSchedule";

/** A group and the work items in it, each with a row of its own. */
export type GanttRow<Group> = ChartRow &
  ({ kind: "heading"; group: Group } | { kind: "bars"; item: WorkItem; placeKey: string });

interface GanttGroup {
  value: string;
  items: readonly WorkItem[] | undefined;
}

function toSortKey(item: WorkItem): string {
  const span = readDaySpan(item);
  return span ? `${span.first} ${span.last}` : "";
}

/** Without a chosen order, whatever starts first comes first. */
export function sortByStart(items: readonly WorkItem[]): WorkItem[] {
  return items.toSorted((one, other) => toSortKey(one).localeCompare(toSortKey(other)));
}

export function listGanttRows<Group extends GanttGroup>(
  groups: readonly Group[],
  isGrouped: boolean,
): GanttRow<Group>[] {
  return groups.flatMap((group): GanttRow<Group>[] => {
    const rows = (group.items ?? []).map((item): GanttRow<Group> => {
      const placeKey = toPlaceKey(group.value, item.id);
      const bars = [{ placeKey, item, lane: 0 }];
      return { key: placeKey, kind: "bars", laneCount: 1, bars, item, placeKey };
    });
    if (!isGrouped) return rows;
    return [
      { key: `group ${group.value}`, kind: "heading", laneCount: 0, bars: [], group },
      ...rows,
    ];
  });
}

/**
 * The lines between the rows. A work item in several groups has several rows: the line stays in a group with
 * both of its ends, if there is one.
 */
export function drawDependencies(
  dependencies: readonly Dependency[],
  groups: readonly GanttGroup[],
): ChartLink[] {
  const valuesByItem = new Map<string, string[]>();
  for (const { value, items = [] } of groups) {
    for (const { id } of items) valuesByItem.set(id, [...(valuesByItem.get(id) ?? []), value]);
  }
  return dependencies.flatMap(({ id, first, second, isContradicted }) => {
    const from = valuesByItem.get(first.id) ?? [];
    const to = valuesByItem.get(second.id) ?? [];
    const common = from.find((value) => to.includes(value));
    const [fromValue, toValue] = [common ?? from[0], common ?? to[0]];
    if (fromValue === undefined || toValue === undefined) return [];
    return {
      key: id,
      fromPlace: toPlaceKey(fromValue, first.id),
      toPlace: toPlaceKey(toValue, second.id),
      isContradicted,
    };
  });
}
