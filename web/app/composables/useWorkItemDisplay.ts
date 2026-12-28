interface WorkItemDisplayControl {
  display: ComputedRef<WorkItemDisplay>;
  /** Applies `changes` at once and remembers them on the account. */
  changeDisplay(changes: Partial<WorkItemDisplay>): void;
}

/**
 * How the user likes to see the work items of the workspace. `loadWorkItemDisplay()` keeps it in line with
 * the account. When a change cannot be saved, it still applies and `<UnsavedNotice>` says so.
 */
export function useWorkItemDisplay(workspaceId: string): WorkItemDisplayControl {
  const settings = useNuxtApp().$settings.openWorkItemDisplay(workspaceId);
  return { display: settings.values, changeDisplay: settings.change };
}

/** Asks the account now and when the user comes back to the tab. Whoever shows an open work item calls this. */
export function loadWorkItemDisplay(workspaceId: string): void {
  const settings = useNuxtApp().$settings.openWorkItemDisplay(workspaceId);
  void settings.refresh();
  onScopeDispose(onTabReturn(() => void settings.refresh()));
}
