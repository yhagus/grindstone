import type { components } from "../generated/api";
import { isSame } from "./storedValue";
import type { PageVisibility } from "./workspaceTree";

export type PageSharingState = components["schemas"]["v1PageSharing"];
type PagePermission = PageSharingState["people"][number]["permissions"][number];

/** What somebody selected for a restricted page can get beside viewing it, which all of them may. */
export type SharedPermission = Exclude<PagePermission, "page.view">;
export const SHARED_PERMISSIONS: readonly SharedPermission[] = [
  "page.comment",
  "page.edit",
  "page.share",
  "page.delete",
];

/** The most that the API takes. */
export const MOST_PAGE_PEOPLE = 200;

/** Who can open a page, as a form edits it. */
export interface PageAudience {
  visibility: PageVisibility;
  /** What each person selected may do beside viewing, by the ID of the user. */
  people: Readonly<Record<string, readonly SharedPermission[]>>;
}

export function readPageAudience({ visibility, people }: PageSharingState): PageAudience {
  return {
    visibility,
    people: Object.fromEntries(
      people.map(({ id, permissions }) => [
        id,
        SHARED_PERMISSIONS.filter((permission) => permissions.includes(permission)),
      ]),
    ),
  };
}

/**
 * Makes the changes that lead from `before` to `edited` in `stored`, for each person alone, so that nobody
 * takes back what somebody else saved about another person.
 */
export function rebasePageAudience(
  before: PageAudience,
  edited: PageAudience,
  stored: PageAudience,
): PageAudience {
  const isChanged = (id: string): boolean => !isSame(before.people[id], edited.people[id]);
  const kept = Object.entries(stored.people).filter(([id]) => !isChanged(id));
  const changed = Object.entries(edited.people).filter(([id]) => isChanged(id));
  return {
    visibility: before.visibility === edited.visibility ? stored.visibility : edited.visibility,
    people: Object.fromEntries([...kept, ...changed]),
  };
}
