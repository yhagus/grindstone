import type { components } from "../generated/api";
import { isRefusal } from "./api";
import { toProjectPath } from "./planning";
import type { AddressedProject } from "./planning";

/** A period for which a project plans work. */
export type Cycle = components["schemas"]["v1CycleView"];
export type CycleState = Cycle["state"];
export type CycleSettings = components["schemas"]["v1CycleSettings"];
/** The plan of a cycle beside its delivery: as it is now, or as it was when the cycle was closed. */
export type CycleReport = components["schemas"]["v1CycleReport"];
export type CycleScope = NonNullable<CycleReport["scope"]>;
export type CycleWorkload = NonNullable<CycleReport["workload"]>;
/** A work item as it was when its cycle was closed. */
export type CycleResult = components["schemas"]["v1CycleResult"];
/** What closing a cycle, or transferring its unfinished work, came to. */
export type CycleClosure = components["schemas"]["v1CycleClosure"];
/** What somebody who manages cycles can do about the end of one. */
export type CycleClosureTask = "close" | "transfer";

type RefusalDetail = NonNullable<components["schemas"]["ErrorResponse"]["details"]>[number];
/** The work items of a refused change that another active cycle has. Of hidden ones, only the number is known. */
export type ConflictingItems = NonNullable<RefusalDetail["conflictingItems"]>;

/** What the form of a cycle edits. */
export interface CycleContent {
  name: string;
  description: string;
  /** A user ID, or empty for nobody. */
  ownerId: string;
  /** `YYYY-MM-DD`, like `endDate`. Both days belong to the cycle. */
  startDate: string;
  endDate: string;
}

export function readCycleContent(cycle: Cycle): CycleContent {
  const { name, description = "", owner, startDate, endDate } = cycle;
  return { name, description, ownerId: owner?.id ?? "", startDate, endDate };
}

/** The states in the order in which people look for them. */
const CYCLE_STATES: readonly CycleState[] = ["ACTIVE", "PLANNED", "CLOSED"];

export interface CycleGroup {
  state: CycleState;
  cycles: Cycle[];
}

/** Parts `cycles`, which are in the order of their dates, by state. The last closed one comes first. */
export function groupCycles(cycles: readonly Cycle[]): CycleGroup[] {
  return CYCLE_STATES.map((state) => {
    const found = cycles.filter((cycle) => cycle.state === state);
    return { state, cycles: state === "CLOSED" ? found.toReversed() : found };
  }).filter((group) => group.cycles.length > 0);
}

export function toCyclePath(slug: string, project: AddressedProject, cycleId: string): string {
  return `${toProjectPath(slug, project)}/cycles/${cycleId}`;
}

/** The cycles that can take the unfinished work of `source`: those that start later and are not closed. */
export function findDestinations(cycles: readonly Cycle[], source: Cycle): Cycle[] {
  return cycles.filter(
    ({ state, startDate }) => state !== "CLOSED" && startDate > source.startDate,
  );
}

/** The work items for which the API refused to start a cycle or to add to it. */
export function findConflictingItems(error: unknown): ConflictingItems | undefined {
  if (!isRefusal(error, "WORK_ITEM_IN_ACTIVE_CYCLE")) return undefined;
  return error.details.find(({ conflictingItems }) => conflictingItems)?.conflictingItems;
}
