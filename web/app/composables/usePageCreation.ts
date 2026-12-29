interface PageCreation {
  /** Whether there is a place in which the user may create a page. */
  canCreatePage: ComputedRef<boolean>;
  /** Opens the form for a new page, with the place that fits the open entry. */
  openPageCreation(): void;
}

/** Creates a page from wherever the user is. In the tree and on a page, `useTreeActions()` offers the same. */
export function usePageCreation(): PageCreation {
  const { tree } = useWorkspaceTree();
  const openEntry = useOpenTreeEntry();
  const { openTreeDialog } = useTreeDialog();
  const place = computed(() => tree.value && findPagePlaceToOffer(tree.value, openEntry.value));

  return {
    canCreatePage: computed(() => place.value !== undefined),
    openPageCreation() {
      if (place.value) openTreeDialog("create-page", place.value.id);
    },
  };
}
