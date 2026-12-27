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

/** What to save instead of favorites that the API refused. */
interface AdaptedFavorites {
  favorites: Favorite[];
  /** Whether favorites that the user added are not in it. */
  lacksNewPins: boolean;
}

/**
 * Adapts `refused`, which holds a favorite that the user may not open. When that was in `known`, the API
 * leaves it out of `current`, and everything else stays. Otherwise it is among the new ones. The API does not
 * say which, so none of them stays, but the order and what the user removed do.
 */
export function adaptFavorites(
  refused: readonly Favorite[],
  known: SidebarState,
  current: SidebarState,
): AdaptedFavorites {
  const includes = (list: readonly Favorite[], id: string) =>
    list.some((favorite) => favorite.id === id);

  const stillOpen = refused.filter(
    ({ id }) => !includes(known.favorites, id) || includes(current.favorites, id),
  );
  if (stillOpen.length < refused.length) return { favorites: stillOpen, lacksNewPins: false };

  const favorites = refused.filter(({ id }) => includes(current.favorites, id));
  return { favorites, lacksNewPins: favorites.length < refused.length };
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
