import type { components } from "../generated/api";
import type { RelationshipKind } from "./relationships";
import type { DrawnLink } from "./savedViews";
import type { WorkItem } from "./workItems";
import { readDaySpan } from "./workItemSchedule";

/** A relationship as the API lists it for many work items, only if the user may view both. */
export type WorkItemLink = components["schemas"]["v1WorkItemLinkView"];

/** A relationship that says which of two work items comes first. */
export interface Dependency {
  id: string;
  first: WorkItem;
  second: WorkItem;
  /** What each of them reads, such as "Blocks" and "Blocked by". */
  firstReading: string;
  secondReading: string;
  /** Whether the second one starts before the first one ends. On the same day, one can follow the other. */
  isContradicted: boolean;
}

/** The kinds that every workspace starts with and that say an order. They keep their keys under other names. */
const STANDARD_FIRST: Partial<Record<string, DrawnLink["first"]>> = {
  blocks: "outward",
  depends_on: "inward",
};

/** What a Gantt draws until somebody chooses. */
export function listStandardLinks(kinds: readonly RelationshipKind[]): DrawnLink[] {
  return kinds.flatMap(({ id, outwardKey }) => {
    const first = STANDARD_FIRST[outwardKey];
    return first ? [{ kindId: id, first }] : [];
  });
}

/** Leaves out everything of a link when `findItem` does not know both of its work items. */
export function listDependencies(
  links: readonly WorkItemLink[],
  {
    drawn,
    kinds,
    findItem,
  }: {
    drawn: readonly DrawnLink[];
    kinds: readonly RelationshipKind[];
    findItem: (itemId: string) => WorkItem | undefined;
  },
): Dependency[] {
  return links.flatMap(({ id, kindId, fromId, toId }) => {
    const rule = drawn.find((link) => link.kindId === kindId);
    const kind = kinds.find((one) => one.id === kindId);
    const from = findItem(fromId);
    const to = findItem(toId);
    if (!rule || !kind || !from || !to) return [];
    const outward = { item: from, reading: kind.name };
    const inward = { item: to, reading: kind.inverseName };
    const [first, second] = rule.first === "outward" ? [outward, inward] : [inward, outward];
    const firstSpan = readDaySpan(first.item);
    const secondSpan = readDaySpan(second.item);
    return {
      id,
      first: first.item,
      second: second.item,
      firstReading: first.reading,
      secondReading: second.reading,
      isContradicted:
        firstSpan !== undefined && secondSpan !== undefined && secondSpan.first < firstSpan.last,
    };
  });
}
