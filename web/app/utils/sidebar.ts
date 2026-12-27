import type { components } from "../generated/api";
import type { DashboardIdentity } from "./dashboards";

/** What a sidebar belongs to: a dashboard outside any workspace, or the ID of a workspace. */
export type SidebarScope = string;

/**
 * How the user arranged a sidebar. Sections and favorite destinations have the IDs of the registries. In a
 * workspace this follows the account. The sidebar of a dashboard stays on the device, and nothing in it
 * can be hidden, ordered or pinned.
 */
export type SidebarState = components["schemas"]["v1Navigation"];

export const SIDEBAR_WIDTH = { least: 200, most: 480, step: 20, initial: 240 } as const;

/** The most that the API takes. */
export const MOST_FAVORITES = 50;
export const MOST_EXPANDED_BRANCHES = 500;

/** The same as in internal/biz/workspace_navigation.go. */
export const DEFAULT_SIDEBAR: SidebarState = {
  sidebarWidth: SIDEBAR_WIDTH.initial,
  collapsed: false,
  collapsedGroups: [],
  hiddenSections: [],
  sectionOrder: [],
  favorites: [],
  expandedBranches: [],
};

type Favorite = SidebarState["favorites"][number];

const FAVORITE_TYPES: readonly Favorite["type"][] = ["destination", "project", "folder", "list"];

export const SIDEBAR_FIELDS = [
  "sidebarWidth",
  "collapsed",
  "collapsedGroups",
  "hiddenSections",
  "sectionOrder",
  "favorites",
  "expandedBranches",
] as const satisfies (keyof SidebarState)[];

/** Local storage holds the scope of the last open page here. */
const LAST_SCOPE_KEY = "sidebar-last-scope";

export function limitSidebarWidth(width: number): number {
  return Math.round(Math.min(SIDEBAR_WIDTH.most, Math.max(SIDEBAR_WIDTH.least, width)));
}

export function isDashboardScope(scope: SidebarScope): scope is DashboardIdentity {
  return scope === "staff" || scope === "administrator";
}

/** The valid parts of a stored sidebar. */
export function readSidebar(stored: unknown): Partial<SidebarState> {
  const { sidebarWidth, collapsed, ...lists } = toRecord(stored);
  return dropMissing<SidebarState>({
    sidebarWidth:
      typeof sidebarWidth === "number" && Number.isFinite(sidebarWidth)
        ? limitSidebarWidth(sidebarWidth)
        : undefined,
    collapsed: typeof collapsed === "boolean" ? collapsed : undefined,
    collapsedGroups: readNames(lists.collapsedGroups),
    hiddenSections: readNames(lists.hiddenSections),
    sectionOrder: readNames(lists.sectionOrder),
    favorites: Array.isArray(lists.favorites) ? lists.favorites.filter(isFavorite) : undefined,
    expandedBranches: readNames(lists.expandedBranches),
  });
}

/**
 * The favorites to save instead of `refused`, which holds one that the user may no longer open. The
 * API leaves that one out of `current`, although it was in `known`.
 */
export function adaptFavorites(
  refused: Partial<SidebarState>,
  known: SidebarState,
  current: SidebarState,
): Partial<SidebarState> {
  const includes = (list: SidebarState["favorites"], id: string) =>
    list.some((favorite) => favorite.id === id);
  return {
    favorites: refused.favorites?.filter(
      ({ id }) => !includes(known.favorites, id) || includes(current.favorites, id),
    ),
  };
}

export function readLastSidebarScope(): SidebarScope | undefined {
  try {
    return localStorage.getItem(LAST_SCOPE_KEY) ?? undefined;
  } catch {
    return undefined;
  }
}

export function storeLastSidebarScope(scope: SidebarScope): void {
  try {
    localStorage.setItem(LAST_SCOPE_KEY, scope);
  } catch {
    // The browser blocks site data.
  }
}

function readNames(value: unknown): string[] | undefined {
  return Array.isArray(value) ? value.filter((name) => typeof name === "string") : undefined;
}

function isFavorite(value: unknown): value is Favorite {
  const { type, id } = toRecord(value);
  return FAVORITE_TYPES.some((known) => known === type) && typeof id === "string";
}
