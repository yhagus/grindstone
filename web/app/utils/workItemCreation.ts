import type { components } from "../generated/api";
import type { CommentPlace } from "./comments";
import type { PassageAnchor } from "./pagePassages";
import { parseJson, toRecord } from "./storedValue";
import { listCreatableLists } from "./subItems";
import type { SavedWorkItemValues } from "./workItems";
import { listBranch } from "./workspaceTree";
import type { ReachedNode, TreeEntry, WorkspaceTree } from "./workspaceTree";

/** What the user saved of a new work item, whatever is valid by now. Only they see it. */
export type WorkItemDraft = components["schemas"]["v1WorkItemDraftView"];

/** The draft or template whose values the form for a new work item has. */
export interface FormStart {
  kind: "draft" | "template";
  id: string;
  /** Another one after each change. */
  revision: string;
  values: SavedWorkItemValues;
}

/** The comment, or the passage of a page, that becomes a work item. */
export type ConversionSource = (CommentPlace & { commentId: string }) | PassageSource;

export interface PassageSource {
  pageId: string;
  passage: PassageAnchor;
  /** The selected text. */
  quote: string;
}

export function isPassageSource(source: ConversionSource): source is PassageSource {
  return "passage" in source;
}

/** What the API needs to create the work item from `source`, besides its values. */
export interface ConversionRequest {
  source: ConversionSource;
  /** Made once for the open form. With it, the API answers a retry with the work item that it created before. */
  conversionKey: string;
}

/** `crypto.randomUUID()` would need HTTPS. */
export function createConversionKey(): string {
  const bytes = crypto.getRandomValues(new Uint8Array(16));
  // The digits that say which kind of UUID this is.
  bytes[6] = ((bytes[6] ?? 0) & 0x0f) | 0x40;
  bytes[8] = ((bytes[8] ?? 0) & 0x3f) | 0x80;
  const digits = Array.from(bytes, (byte) => byte.toString(16).padStart(2, "0")).join("");
  return digits.replace(/^(.{8})(.{4})(.{4})(.{4})(.{12})$/, "$1-$2-$3-$4-$5");
}

/** Local storage has the list of the last new work item under this key, by the ID of the workspace. */
const LAST_LISTS_KEY = "last-work-item-lists";

export function toFormStart(
  kind: FormStart["kind"],
  { id, updatedAt, values }: Pick<WorkItemDraft, "id" | "updatedAt" | "values">,
): FormStart {
  return { kind, id, revision: updatedAt, values };
}

/** Every list in which the user may create work items, in the order of the tree. */
export function listEveryCreatableList(tree: WorkspaceTree): ReachedNode[] {
  return tree.projects.flatMap(({ id }) => listCreatableLists(tree, id));
}

/**
 * The list to offer first for a new work item while `openEntry` is open: that list, or one of the open
 * project or folder, or the one that the user chose last on this device. Within a project or folder, the
 * last one comes first too. `undefined` when only the user can tell.
 */
export function findListToOffer(
  tree: WorkspaceTree,
  openEntry: TreeEntry | undefined,
): ReachedNode | undefined {
  const lists = listEveryCreatableList(tree);
  const lastListId = readLastLists()[tree.workspaceId];
  const last = lists.find(({ id }) => id === lastListId);
  if (!openEntry) return last;

  const open = lists.find(({ id }) => id === openEntry.id);
  if (open) return open;
  // A page holds no lists, and in this one the user may not create anything: the project is the closest place.
  const isWithoutLists = openEntry.kind === "list" || openEntry.kind === "page";
  const place = isWithoutLists ? tree.find(openEntry.projectId) : openEntry;
  const idsThere = new Set(place ? listBranch(tree, place).map(({ id }) => id) : []);
  const listsThere = lists.filter(({ id }) => idsThere.has(id));
  return listsThere.find((list) => list === last) ?? listsThere[0] ?? last;
}

export function rememberLastList(workspaceId: string, listId: string): void {
  try {
    const lists = { ...readLastLists(), [workspaceId]: listId };
    localStorage.setItem(LAST_LISTS_KEY, JSON.stringify(lists));
  } catch {
    // The browser blocks site data.
  }
}

function readLastLists(): Partial<Record<string, unknown>> {
  try {
    return toRecord(parseJson(localStorage.getItem(LAST_LISTS_KEY)));
  } catch {
    return {};
  }
}

/** The page with the drafts of the user in the workspace at `slug`. */
export function toDraftsPath(slug: string): string {
  return `/${slug}/work-items/drafts`;
}
