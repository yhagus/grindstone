import { ChartColumn, Inbox, LayoutList, Package, PanelsTopLeft, RefreshCw } from "@lucide/vue";
import type { Component } from "vue";

import type { components } from "../generated/api";

/** A part of a project, as the project arranged it. */
export type ProjectFeature = components["schemas"]["ProjectViewFeature"];
export type ProjectFeatureKey = ProjectFeature["key"];

interface FeatureEntry {
  label: Record<Locale, string>;
  icon: Component;
  /** The part after the address of the project. Absent until the feature has a screen. */
  path?: string;
}

/**
 * Every feature that a project can have. The API says which are available and in which order a project
 * shows them. The spec that builds a feature adds its `path` here.
 */
export const PROJECT_FEATURES: Record<ProjectFeatureKey, FeatureEntry> = {
  work_items: {
    label: defineMessages({ en: "All work items", id: "Semua item kerja" }),
    icon: LayoutList,
  },
  cycles: { label: defineMessages({ en: "Cycles", id: "Siklus" }), icon: RefreshCw },
  modules: { label: defineMessages({ en: "Modules", id: "Modul" }), icon: Package },
  intake: { label: defineMessages({ en: "Intake", id: "Permintaan masuk" }), icon: Inbox },
  views: { label: defineMessages({ en: "Views", id: "Tampilan" }), icon: PanelsTopLeft },
  analytics: { label: defineMessages({ en: "Analytics", id: "Analitik" }), icon: ChartColumn },
};

/** Whether any feature has a screen yet that a project could lead to. */
export const HAS_FEATURE_SCREENS = Object.values(PROJECT_FEATURES).some(({ path }) => path);

/** The features that members can open, in the order of the project. */
export function listOpenFeatures(features: ProjectFeature[]): ProjectFeature[] {
  return features.filter(({ enabled, available }) => enabled && available);
}
