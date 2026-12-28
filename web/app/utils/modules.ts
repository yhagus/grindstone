import type { components } from "../generated/api";
import { startDraftId } from "./draftEntries";
import { toProjectPath } from "./planning";
import type { AddressedProject } from "./planning";

/** A deliverable for which a project groups work. */
export type Module = components["schemas"]["v1ModuleView"];
export type ModuleStatus = Module["status"];

/** A link in the form. The API knows links only by their order, so the ID holds within the form alone. */
export interface ModuleLinkContent {
  id: string;
  title: string;
  url: string;
}

/** What the form of a module edits. */
export interface ModuleContent {
  name: string;
  description: string;
  status: ModuleStatus;
  /** A user ID, or empty for nobody. */
  leadId: string;
  /** User IDs in their own order, so that the same people are the same value. */
  memberIds: readonly string[];
  /** `YYYY-MM-DD` or empty for none, like `dueDate`. */
  startDate: string;
  dueDate: string;
  links: readonly ModuleLinkContent[];
}

/** What a request to create or change a module holds. */
type ModuleBody = Partial<Omit<ModuleContent, "memberIds" | "links">> & {
  memberIds?: string[];
  links?: components["schemas"]["v1ModuleLink"][];
};

/** How many links the API accepts for one module. */
export const MOST_MODULE_LINKS = 50;

export function readModuleContent(module: Module): ModuleContent {
  const { name, description = "", status, lead, members = [], startDate, dueDate } = module;
  return {
    name,
    description,
    status,
    leadId: lead?.id ?? "",
    memberIds: members.map(({ id }) => id).toSorted(),
    startDate,
    dueDate,
    links: (module.links ?? []).map((link, index) => ({ id: `link-${index}`, ...link })),
  };
}

export function toModuleBody(edits: Partial<ModuleContent>): ModuleBody {
  const { memberIds, links, ...others } = edits;
  return {
    ...others,
    ...(memberIds && { memberIds: [...memberIds] }),
    ...(links && { links: links.map(({ title, url }) => ({ title, url })) }),
  };
}

export function startModuleLink(): ModuleLinkContent {
  return { id: startDraftId(), title: "", url: "" };
}

export function toModulePath(slug: string, project: AddressedProject, moduleId: string): string {
  return `${toProjectPath(slug, project)}/modules/${moduleId}`;
}
