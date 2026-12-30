import { automationRunMessages } from "~/messages/automationRuns";

/** What came of something, as `<StateMark>` shows it, with a sentence that explains it. */
export interface DescribedOutcome extends StateLook {
  label: string;
  detail: string;
}

interface AutomationRunTexts {
  nameRule(rule: AutomationRunRule): string;
  /** The same within a sentence, such as the title of a run. */
  nameRuleInSentence(rule: Pick<AutomationRunRule, "name" | "isHidden">): string;
  /** The name of whoever started a run, or that their account is deleted, within a sentence. */
  nameInitiator(run: Pick<AutomationRun, "initiator" | "incomingEventId">): string;
  describeOutcome(run: Pick<AutomationRun, "state" | "reason">): DescribedOutcome;
  /** What became of an action of `run`. */
  describeResult(action: AutomationRunAction, run: AutomationRun): DescribedOutcome;
  describeAttempt(attempt: AutomationRunAttempt): { label: string; detail: string };
}

/**
 * Puts what came of automation runs into words, in the current language. The API can be newer than this build,
 * so that everything has a text for a state or reason that nobody knows here.
 */
export function useAutomationRunTexts(): AutomationRunTexts {
  const messages = useMessages(automationRunMessages);

  function describeReason(reason: AutomationRunReason): { label: string; detail: string } {
    return messages.value.reasons[reason] ?? messages.value.unknownReason;
  }

  return {
    nameRule: ({ isHidden, name }) => (isHidden || !name ? messages.value.hiddenRule : name),
    nameRuleInSentence: ({ isHidden, name }) =>
      isHidden || !name ? messages.value.hiddenRuleInSentence : name,
    nameInitiator: ({ initiator, incomingEventId }) =>
      incomingEventId ? messages.value.incoming : (initiator?.name ?? messages.value.deletedPerson),
    describeOutcome({ state, reason }) {
      const text = messages.value.states[state] ?? messages.value.unknownState;
      const look = RUN_STATE_LOOKS[state] ?? UNKNOWN_STATE_LOOK;
      if (!reason) return { ...look, ...text };
      const { label, detail } = describeReason(reason);
      return { ...look, ...RUN_REASON_LOOKS[reason], label: `${text.label}: ${label}`, detail };
    },
    describeResult({ isHidden, state, reason }, run) {
      const { states, hidden, hiddenDetail, refusals, refusal } = messages.value.actions;
      if (isHidden) return { ...HIDDEN_LOOK, label: hidden, detail: hiddenDetail };
      if (!state || !(state in states))
        return { ...UNKNOWN_STATE_LOOK, ...messages.value.unknownState };
      const result = { ...ACTION_STATE_LOOKS[state], label: states[state], detail: "" };
      if (state === "failed") return { ...result, detail: refusals[reason ?? ""] ?? refusal };
      if (state !== "skipped" || !run.reason) return result;
      return {
        ...result,
        ...RUN_REASON_LOOKS[run.reason],
        detail: describeReason(run.reason).detail,
      };
    },
    describeAttempt: ({ outcome }) =>
      messages.value.attempts.outcomes[outcome] ?? messages.value.attempts.unknownOutcome,
  };
}
