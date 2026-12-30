import { ChartColumn, Inbox, LayoutList, Package, PanelsTopLeft, RefreshCw } from "@lucide/vue";
import type { Component } from "vue";

import type { components } from "../generated/api";
import type { WorkspacePermission } from "./workspaceRoles";

/** A part of a project, as the project arranged it. */
export type ProjectFeature = components["schemas"]["ProjectViewFeature"];
export type ProjectFeatureKey = ProjectFeature["key"];

interface FeatureEntry {
  label: Record<Locale, string>;
  icon: Component;
  /** The part after the address of the project. Absent until the feature has a screen. */
  path?: string;
  /** Each of them opens the screen. Absent when everybody finds something there. */
  permissions?: readonly WorkspacePermission[];
}

/**
 * Every feature that a project can have. The API says which are available and in which order a project
 * shows them. The spec that builds a feature adds its `path` here.
 */
export const PROJECT_FEATURES: Record<ProjectFeatureKey, FeatureEntry> = {
  work_items: {
    label: defineMessages({ en: "All work items", id: "Semua item kerja" }),
    icon: LayoutList,
    path: "/work-items",
  },
  cycles: {
    label: defineMessages({ en: "Cycles", id: "Siklus" }),
    icon: RefreshCw,
    path: "/cycles",
  },
  modules: {
    label: defineMessages({ en: "Modules", id: "Modul" }),
    icon: Package,
    path: "/modules",
  },
  intake: {
    label: defineMessages({ en: "Intake", id: "Permintaan masuk" }),
    icon: Inbox,
    path: "/intake",
    permissions: ["intake.view", "intake.submit", "intake.manage"],
  },
  views: { label: defineMessages({ en: "Views", id: "Tampilan" }), icon: PanelsTopLeft },
  analytics: { label: defineMessages({ en: "Analytics", id: "Analitik" }), icon: ChartColumn },
};

/** The features that somebody with `permissions` in the project can open, in the order of the project. */
export function listOpenFeatures(
  features: ProjectFeature[],
  permissions: readonly WorkspacePermission[],
): ProjectFeature[] {
  return features.filter(({ key, enabled, available }) => {
    const { permissions: opening } = PROJECT_FEATURES[key];
    const isPermitted = !opening || opening.some((each) => permissions.includes(each));
    return enabled && available && isPermitted;
  });
}
