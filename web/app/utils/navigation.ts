import type { Component } from "vue";
import type { RouteLocationNormalized } from "vue-router";

import type { components } from "../generated/api";
import { isSame } from "./storedValue";
import type { WorkspacePermission } from "./workspaceRoles";

export type Permission = components["schemas"]["v1UserView"]["permissions"][number];

/** A screen that the navigation of a dashboard leads to. */
export interface Destination {
  /** Stays the same for good, because stored choices of users refer to it. */
  id: string;
  /** In a workspace, the part after the address of the workspace. */
  path: string;
  /** Also the title of the screen, except for the first one of a dashboard or workspace. */
  label: Record<Locale, string>;
  icon: Component;
  /** Whether it is in the navigation along the bottom of a narrow screen, which has room for four. */
  isFrequent?: boolean;
  /**
   * Who gets to see it. Everyone on the dashboard, when absent. This only keeps the navigation short:
   * the screen and the API check the access themselves. For a screen of a workspace, it lists
   * permissions in that workspace, and one of them is enough.
   */
  visibleTo?: Permission | readonly WorkspacePermission[];
  /** One of these permissions is enough in a single project, folder or list of the workspace too. */
  visibleAnywhereTo?: readonly WorkspacePermission[];
}

export interface DestinationSection {
  /** Stays the same for good, like the ID of a destination. */
  id: string;
  /** Users can fold a section with a title and, in a workspace, hide it and change its place. */
  title?: Record<Locale, string>;
  destinations: Destination[];
}

/** A destination as the user sees it: in their language, with its whole path. */
export type NavigationLink = Pick<Destination, "id" | "path" | "icon" | "isFrequent"> & {
  label: string;
  /** Tells it apart from others with the same label, for example the way to a list. */
  detail?: string;
  /** How many unread notifications wait there. Absent for a screen without any of its own. */
  unreadCount?: number;
};

export interface NavigationSection {
  id: string;
  title?: string;
  links: NavigationLink[];
}

/** One step on the way to the open screen. A section has no path, because it is not a screen. */
export interface Breadcrumb {
  label: string;
  path?: string;
  icon?: Component;
}

/**
 * Whether two addresses of a page are about the same thing within the workspace, such as one role. The
 * workspace itself can move to another address.
 */
export function isSamePlace(one: RouteLocationNormalized, other: RouteLocationNormalized): boolean {
  return isSame(readPlace(one), readPlace(other));
}

function readPlace({ params }: RouteLocationNormalized): Record<string, unknown> {
  return { ...params, workspace: undefined };
}
