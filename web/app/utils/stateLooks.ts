import { CircleHelp } from "@lucide/vue";
import type { Component } from "vue";

/** How `<StateMark>` shows a state, beside its text. */
export interface StateLook {
  icon: Component;
  colors: string;
}

export const STATE_COLORS = {
  neutral: "bg-secondary text-foreground",
  active: "bg-theme-subtle text-theme-text",
  positive: "bg-success-subtle text-success",
  negative: "bg-danger-subtle text-destructive",
  /** For what somebody has to repair. */
  problem: "bg-warning-subtle text-warning",
};

/** The API can be newer than this build. */
export const UNKNOWN_STATE_LOOK: StateLook = { icon: CircleHelp, colors: STATE_COLORS.neutral };
