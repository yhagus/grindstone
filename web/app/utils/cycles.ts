import type { components } from "../generated/api";
import { isRefusal } from "./api";
import type { Project } from "./projects";

/** A period for which a project plans work. */
export type Cycle = components["schemas"]["v1CycleView"];
export type CycleState = Cycle["state"];
export type CycleSettings = components["schemas"]["v1CycleSettings"];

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

/**
 * The project whose plans a page shows. Of a project that the user reaches only in part, nothing but the
 * ID is known.
 */
export type PlanningProject = Pick<Project, "id" | "permissions"> &
  Partial<Pick<Project, "name" | "identifier" | "archivedAt" | "updatedAt">>;

/** How many work items one request can add. */
export const MOST_ADDED_ITEMS = 100;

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

/** What the address of a project needs. */
type AddressedProject = Pick<PlanningProject, "id" | "identifier">;

/** The address of a project. One that the user reaches only in part has its ID there. */
export function toProjectPath(slug: string, { id, identifier }: AddressedProject): string {
  return `/${slug}/projects/${identifier ?? id}`;
}

export function toCyclePath(slug: string, project: AddressedProject, cycleId: string): string {
  return `${toProjectPath(slug, project)}/cycles/${cycleId}`;
}

/** The work items for which the API refused to start a cycle or to add to it. */
export function findConflictingItems(error: unknown): ConflictingItems | undefined {
  if (!isRefusal(error, "WORK_ITEM_IN_ACTIVE_CYCLE")) return undefined;
  return error.details.find(({ conflictingItems }) => conflictingItems)?.conflictingItems;
}
