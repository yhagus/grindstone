interface SectionOutcome<Outcome> {
  /** What the user did last in the section, to be read out. */
  outcome: Readonly<ShallowRef<Outcome | undefined>>;
  /** Why the API refused the last change, when the button for it is gone since and cannot say so. */
  problem: ComputedRef<string | undefined>;
  /** Replaces what is said about the change before. `undefined` says nothing. */
  announce(outcome: Outcome | undefined): void;
  /**
   * Runs `change` for a button that it can take away, and announces what that returns. It throws a refusal
   * only while `isButtonThere`, for the button to explain. The focus moves to `frame` when the button is gone.
   */
  runForButton(change: () => Promise<Outcome>, isButtonThere: () => boolean): Promise<void>;
}

/**
 * What came of the changes in a section of the open work item, such as its sub-items. `explain` knows the
 * refusals that only this section has.
 */
export function useSectionOutcome<Outcome>(
  frame: Readonly<ShallowRef<HTMLElement | null>>,
  explain: (error: unknown) => string | undefined,
): SectionOutcome<Outcome> {
  const { describeApiError } = useApiErrorMessages();
  const outcome = shallowRef<Outcome>();
  const refusal = shallowRef<unknown>();

  function announce(result: Outcome | undefined): void {
    outcome.value = result;
    refusal.value = undefined;
  }

  return {
    outcome,
    problem: computed(() =>
      refusal.value ? (explain(refusal.value) ?? describeApiError(refusal.value)) : undefined,
    ),
    announce,
    async runForButton(change, isButtonThere) {
      announce(undefined);
      try {
        announce(await change());
      } catch (error) {
        if (isButtonThere()) throw error;
        refusal.value = error;
      }
      await nextTick();
      if (document.activeElement === document.body) frame.value?.focus();
    },
  };
}
