import type { Project } from "./projects";

/**
 * The project whose plans a page shows. Of a project that the user reaches only in part, nothing but the
 * ID is known.
 */
export type PlanningProject = Pick<Project, "id" | "permissions"> &
  Partial<Pick<Project, "name" | "identifier" | "archivedAt" | "updatedAt">>;

/** How many work items one request can add. */
export const MOST_ADDED_ITEMS = 100;

/** What the address of a project needs. */
export type AddressedProject = Pick<PlanningProject, "id" | "identifier">;

/** The address of a project. One that the user reaches only in part has its ID there. */
export function toProjectPath(slug: string, { id, identifier }: AddressedProject): string {
  return `/${slug}/projects/${identifier ?? id}`;
}
