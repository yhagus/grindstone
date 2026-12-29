import {
  Archive,
  Ban,
  CircleCheck,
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

import type { AutomationRun, AutomationRunAction } from "./automations";
import { STATE_COLORS } from "./stateLooks";
import type { StateLook } from "./stateLooks";

export type AutomationRunState = AutomationRun["state"];
export type AutomationRunReason = NonNullable<AutomationRun["reason"]>;

export const RUN_STATE_LOOKS: Record<AutomationRunState, StateLook> = {
  pending: { icon: LoaderCircle, colors: STATE_COLORS.active },
  done: { icon: CircleCheck, colors: STATE_COLORS.positive },
  failed: { icon: CircleX, colors: STATE_COLORS.negative },
  skipped: { icon: SkipForward, colors: STATE_COLORS.neutral },
  withheld: { icon: EyeOff, colors: STATE_COLORS.neutral },
};

/** Each action of a run has a state too, but only the run itself is what somebody waits for. */
export const ACTION_STATE_LOOKS: Record<NonNullable<AutomationRunAction["state"]>, StateLook> = {
  pending: { icon: Clock, colors: STATE_COLORS.neutral },
  done: RUN_STATE_LOOKS.done,
  failed: RUN_STATE_LOOKS.failed,
  skipped: RUN_STATE_LOOKS.skipped,
};

/** For a result that the API keeps back. */
export const HIDDEN_LOOK = RUN_STATE_LOOKS.withheld;

/** A skipped run looks like its reason. In yellow is what somebody has to repair. */
export const RUN_REASON_LOOKS: Partial<Record<AutomationRunReason, StateLook>> = {
  rule_disabled: { icon: CirclePause, colors: STATE_COLORS.neutral },
  excluded: { icon: Ban, colors: STATE_COLORS.neutral },
  conditions_not_met: { icon: FilterX, colors: STATE_COLORS.neutral },
  loop: { icon: Repeat, colors: STATE_COLORS.problem },
  chain_limit: { icon: Unlink, colors: STATE_COLORS.problem },
  rule_deleted: { icon: Trash2, colors: STATE_COLORS.neutral },
  rule_changed: { icon: PencilLine, colors: STATE_COLORS.neutral },
  rule_broken: { icon: TriangleAlert, colors: STATE_COLORS.problem },
  missing_grant: { icon: KeyRound, colors: STATE_COLORS.problem },
  out_of_place: { icon: MapPinOff, colors: STATE_COLORS.neutral },
  work_item_unavailable: { icon: Archive, colors: STATE_COLORS.neutral },
};
