/** What the open page adds to the breadcrumbs, for `useNavigation()`. */
export function useAnnouncedBreadcrumbs(): ComputedRef<Breadcrumb[]> {
  const announced = announcedState();
  return computed(() => announced.value?.() ?? []);
}

/**
 * Adds steps to the breadcrumbs for as long as the calling page is open: the way from the destination in
 * the navigation, or from the start of the workspace when the page is below none, to the page itself.
 */
export function announceBreadcrumbs(readSteps: () => Breadcrumb[]): void {
  const announced = announcedState();
  announced.value = readSteps;
  onScopeDispose(() => {
    // The next page may have announced its own already.
    if (announced.value === readSteps) announced.value = undefined;
  });
}

function announcedState(): Ref<(() => Breadcrumb[]) | undefined> {
  return useState<(() => Breadcrumb[]) | undefined>("announced-breadcrumbs", () => undefined);
}
