import { timeTrackingMessages } from "~/messages/timeTracking";

/** What the user did last with a timer or an entry. */
export type TimeOutcome =
  | { kind: "stopped" | "added"; seconds: number }
  | {
      kind:
        | "started"
        | "paused"
        | "resumed"
        | "discarded"
        | "described"
        | "inputDiscarded"
        | "corrected"
        | "deleted";
    };

export interface TimeOutcomeControl {
  /** What to read out about the last change. Empty without one. */
  notice: ComputedRef<string>;
  /** Why the last change was refused, when its button is gone since and cannot say so. */
  problem: ComputedRef<string | undefined>;
  announce(outcome: TimeOutcome | undefined): void;
  /** See `useSectionOutcome()`. */
  runForButton(change: () => Promise<TimeOutcome>, isButtonThere: () => boolean): Promise<void>;
}

/** Says what came of the changes of timers and entries inside `frame`, which takes the focus of a lost button. */
export function useTimeOutcome(
  frame: Readonly<ShallowRef<HTMLElement | null>>,
): TimeOutcomeControl {
  const messages = useMessages(timeTrackingMessages);
  const { formatDuration } = useDurations();
  const { explainTimeRefusal } = useTimeEntryRefusals();
  const { outcome, problem, announce, runForButton } = useSectionOutcome<TimeOutcome>(
    frame,
    explainTimeRefusal,
  );

  const notice = computed(() => {
    if (!outcome.value) return "";
    const { outcome: texts } = messages.value;
    return "seconds" in outcome.value
      ? texts[outcome.value.kind](formatDuration(outcome.value.seconds))
      : texts[outcome.value.kind];
  });

  return { notice, problem, announce, runForButton };
}
