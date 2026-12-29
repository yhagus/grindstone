import {
  Archive,
  Ban,
  CircleCheck,
  CircleHelp,
  CirclePause,
  CircleX,
  Clock,
  EyeOff,
  FilterX,
  KeyRound,
  LoaderCircle,
  MapPinOff,
  PencilLine,
  Repeat,
  SkipForward,
  Trash2,
  TriangleAlert,
  Unlink,
} from "@lucide/vue";
import type { Component } from "vue";

import type { AutomationRun, AutomationRunAction } from "./automations";

export type AutomationRunState = AutomationRun["state"];
export type AutomationRunReason = NonNullable<AutomationRun["reason"]>;

/** How a state looks, beside its text. */
export interface RunStateLook {
  icon: Component;
  colors: string;
}

const NEUTRAL = "bg-secondary text-foreground";
const PROBLEM = "bg-warning-subtle text-warning";

export const RUN_STATE_LOOKS: Record<AutomationRunState, RunStateLook> = {
  pending: { icon: LoaderCircle, colors: "bg-theme-subtle text-theme-text" },
  done: { icon: CircleCheck, colors: "bg-success-subtle text-success" },
  failed: { icon: CircleX, colors: "bg-danger-subtle text-destructive" },
  skipped: { icon: SkipForward, colors: NEUTRAL },
  withheld: { icon: EyeOff, colors: NEUTRAL },
};

/** Each action of a run has a state too, but only the run itself is what somebody waits for. */
export const ACTION_STATE_LOOKS: Record<NonNullable<AutomationRunAction["state"]>, RunStateLook> = {
  pending: { icon: Clock, colors: NEUTRAL },
  done: RUN_STATE_LOOKS.done,
  failed: RUN_STATE_LOOKS.failed,
  skipped: RUN_STATE_LOOKS.skipped,
};

/** For a result that the API keeps back. */
export const HIDDEN_LOOK = RUN_STATE_LOOKS.withheld;

/** A skipped run looks like its reason. In yellow is what somebody has to repair. */
export const RUN_REASON_LOOKS: Partial<Record<AutomationRunReason, RunStateLook>> = {
  rule_disabled: { icon: CirclePause, colors: NEUTRAL },
  excluded: { icon: Ban, colors: NEUTRAL },
  conditions_not_met: { icon: FilterX, colors: NEUTRAL },
  loop: { icon: Repeat, colors: PROBLEM },
  chain_limit: { icon: Unlink, colors: PROBLEM },
  rule_deleted: { icon: Trash2, colors: NEUTRAL },
  rule_changed: { icon: PencilLine, colors: NEUTRAL },
  rule_broken: { icon: TriangleAlert, colors: PROBLEM },
  missing_grant: { icon: KeyRound, colors: PROBLEM },
  out_of_place: { icon: MapPinOff, colors: NEUTRAL },
  work_item_unavailable: { icon: Archive, colors: NEUTRAL },
};

/** The API can be newer than this build. */
export const UNKNOWN_STATE_LOOK: RunStateLook = { icon: CircleHelp, colors: NEUTRAL };
