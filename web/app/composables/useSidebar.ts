interface SidebarControl {
  sidebar: ComputedRef<SidebarState>;
  /** Applies `change` at once and remembers it in this browser. */
  changeSidebar(change: Partial<SidebarState>): void;
  toggleGroup(id: string): void;
}

/**
 * The sidebar of `scope`: its width, whether it is collapsed and which sections are unfolded. While
 * `scope` is `undefined`, because the workspace is not known yet, it stays as it was last.
 */
export function useSidebar(scope: Ref<SidebarScope | undefined>): SidebarControl {
  const lastScope = useState("sidebar-last-scope", readLastSidebarScope);
  const states = useState<Record<SidebarScope, SidebarState>>("sidebars", () => ({}));

  watch(
    scope,
    (current) => {
      if (!current) return;
      lastScope.value = current;
      storeLastSidebarScope(current);
    },
    { immediate: true },
  );

  const shownScope = computed(() => scope.value ?? lastScope.value ?? "");
  const sidebar = computed(
    () => states.value[shownScope.value] ?? readStoredSidebar(shownScope.value),
  );

  function changeSidebar(change: Partial<SidebarState>): void {
    const changed = { ...sidebar.value, ...change };
    changed.width = limitSidebarWidth(changed.width);
    states.value = { ...states.value, [shownScope.value]: changed };
    storeSidebar(shownScope.value, changed);
  }

  return {
    sidebar,
    changeSidebar,
    toggleGroup(id) {
      const { expandedGroups } = sidebar.value;
      changeSidebar({
        expandedGroups: expandedGroups.includes(id)
          ? expandedGroups.filter((group) => group !== id)
          : [...expandedGroups, id],
      });
    },
  };
}
