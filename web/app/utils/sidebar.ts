/** What a sidebar belongs to: the ID of a workspace, or a dashboard outside any workspace. */
export type SidebarScope = string;

export interface SidebarState {
  /** In CSS pixels. */
  width: number;
  isCollapsed: boolean;
  /** The IDs of the unfolded sections. A section without a title never folds. */
  expandedGroups: string[];
}

export const SIDEBAR_WIDTH = { least: 200, most: 480, step: 20, initial: 240 } as const;

/** Local storage holds the sidebar of each scope below this key, as JSON. */
const STORAGE_KEY = "sidebar";
/** Local storage holds the scope of the last open page here. */
const LAST_SCOPE_KEY = "sidebar-last-scope";

export function limitSidebarWidth(width: number): number {
  return Math.round(Math.min(SIDEBAR_WIDTH.most, Math.max(SIDEBAR_WIDTH.least, width)));
}

/** The sidebar as the user left it in this browser, and the default for what they never changed. */
export function readStoredSidebar(scope: SidebarScope): SidebarState {
  const { width, isCollapsed, expandedGroups } = readStoredObject(`${STORAGE_KEY}:${scope}`);
  return {
    width: limitSidebarWidth(
      typeof width === "number" && Number.isFinite(width) ? width : SIDEBAR_WIDTH.initial,
    ),
    isCollapsed: isCollapsed === true,
    expandedGroups: Array.isArray(expandedGroups)
      ? expandedGroups.filter((group) => typeof group === "string")
      : ADMINISTRATION_SECTIONS.map(({ id }) => id),
  };
}

/** Each scope has a key of its own, so that two tabs do not overwrite each other's workspace. */
export function storeSidebar(scope: SidebarScope, state: SidebarState): void {
  writeStorage(`${STORAGE_KEY}:${scope}`, JSON.stringify(state));
}

export function readLastSidebarScope(): SidebarScope | undefined {
  try {
    return localStorage.getItem(LAST_SCOPE_KEY) ?? undefined;
  } catch {
    return undefined;
  }
}

export function storeLastSidebarScope(scope: SidebarScope): void {
  writeStorage(LAST_SCOPE_KEY, scope);
}

function writeStorage(key: string, value: string): void {
  try {
    localStorage.setItem(key, value);
  } catch {
    // The browser blocks site data. The choice then lasts until the page is reloaded.
  }
}

function readStoredObject(key: string): Partial<Record<keyof SidebarState, unknown>> {
  try {
    const stored: unknown = JSON.parse(localStorage.getItem(key) ?? "{}");
    return typeof stored === "object" && stored !== null ? stored : {};
  } catch {
    return {};
  }
}
