interface LoadedAutomationRules {
  /** The rules that apply in the place, from the workspace down. `undefined` until they are loaded. */
  rules: ComputedRef<readonly AutomationRule[] | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The rules stay when it gives no verdict. */
  reload(): Promise<void>;
}

/** The automation rules that apply in one place of the workspace, its own and those from above. */
export function useAutomationRules(
  workspaceId: string,
  place: AutomationPlace,
): LoadedAutomationRules {
  const { loadRules } = useAutomationRequests(workspaceId);
  const { answer, failure, reload } = useSharedAnswer(
    `workspace:${workspaceId}:${place.kind}:${place.id}:automation-rules`,
    () => loadRules(place),
  );
  return { rules: answer, failure, reload };
}
