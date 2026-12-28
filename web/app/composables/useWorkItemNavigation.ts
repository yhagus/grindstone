/** How the open work item appears. A narrow screen always shows it on the full `screen`. */
export type ShownPresentation = WorkItemPresentation | "screen";

/**
 * What the user can do in the list of work items on the open page, for its keys and for the frame around
 * the page. What is not possible at the moment is absent.
 */
export interface WorkItemNavigation {
  selectedId?: string;
  /** Absent while no work item is open. */
  presentation?: ShownPresentation;
  /** These select the neighbour in the list, or open it in place of the open work item. */
  next?: () => void | Promise<void>;
  previous?: () => void | Promise<void>;
  /** Opens the selected work item. */
  open?: () => void;
  close?: () => void;
  /** Shows the open work item in another way, also from now on. */
  present?: (presentation: WorkItemPresentation) => void;
}

/** `undefined` on a page without a list of work items. */
export function useWorkItemNavigation(): ComputedRef<WorkItemNavigation | undefined> {
  const announced = announcedState();
  return computed(() => announced.value?.());
}

/** Tells the frame about the list for as long as the calling component is there. */
export function announceWorkItemNavigation(readNavigation: () => WorkItemNavigation): void {
  const announced = announcedState();
  announced.value = readNavigation;
  onScopeDispose(() => {
    // The list of the next page may be there already.
    if (announced.value === readNavigation) announced.value = undefined;
  });
}

function announcedState(): Ref<(() => WorkItemNavigation) | undefined> {
  return useState<(() => WorkItemNavigation) | undefined>("work-item-navigation", () => undefined);
}
