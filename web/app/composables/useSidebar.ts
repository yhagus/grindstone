interface SidebarControl {
  sidebar: ComputedRef<SidebarState>;
  /** Applies `changes` at once and remembers them. */
  changeSidebar(changes: Partial<SidebarState>): void;
  /** Shows or hides the whole sidebar of a wide screen. */
  toggleSidebar(): void;
  /** Whether the user can hide, order and pin what is in it. Only in a workspace. */
  isPersonal: ComputedRef<boolean>;
}

/**
 * The sidebar of the open workspace, or else of the dashboard of `identity`. While the workspace is not
 * known yet, it stays as it was last. The frame of the dashboard loads it with `loadSidebar()`.
 */
export function useSidebar(identity: DashboardIdentity): SidebarControl {
  const { dashboardSidebars, workspaceSidebars } = useNuxtApp().$settings;
  const scope = useSidebarScope(identity);
  const lastScope = useLastSidebarScope();
  const shownScope = computed(() => scope.value ?? lastScope.value ?? identity);

  const sidebar = computed(() =>
    isDashboardScope(shownScope.value)
      ? dashboardSidebars[shownScope.value].current.value
      : (workspaceSidebars.get(shownScope.value)?.values.value ?? DEFAULT_SIDEBAR),
  );

  function changeSidebar(changes: Partial<SidebarState>): void {
    const { sidebarWidth = sidebar.value.sidebarWidth } = changes;
    const limited = { ...changes, sidebarWidth: limitSidebarWidth(sidebarWidth) };
    if (isDashboardScope(shownScope.value)) {
      dashboardSidebars[shownScope.value].update((latest) => ({ ...latest, ...limited }));
    } else {
      workspaceSidebars.get(shownScope.value)?.change(limited);
    }
  }

  return {
    sidebar,
    changeSidebar,
    toggleSidebar() {
      changeSidebar({ collapsed: !sidebar.value.collapsed });
    },
    isPersonal: computed(() => scope.value !== undefined && !isDashboardScope(scope.value)),
  };
}

/**
 * Asks the account for the sidebar of each workspace that opens, and again when the user comes back to
 * the tab. Only the frame of a dashboard calls this.
 */
export function loadSidebar(identity: DashboardIdentity): void {
  const { openWorkspaceSidebar } = useNuxtApp().$settings;
  const scope = useSidebarScope(identity);
  const lastScope = useLastSidebarScope();

  function load(): void {
    const shown = scope.value ?? lastScope.value;
    if (!shown || isDashboardScope(shown)) return;
    const sidebar = openWorkspaceSidebar(shown);
    if (scope.value) void sidebar.refresh();
  }

  watch(
    scope,
    (current) => {
      if (current) {
        lastScope.value = current;
        storeLastSidebarScope(current);
      }
      load();
    },
    { immediate: true },
  );
  onScopeDispose(onTabReturn(load));
}

/** `undefined` while the workspace is not known yet. */
function useSidebarScope(identity: DashboardIdentity): ComputedRef<SidebarScope | undefined> {
  const openWorkspace = useOpenWorkspace();
  const isOpeningWorkspace = useIsOpeningWorkspace();
  return computed(() => {
    if (identity === "administrator") return identity;
    return openWorkspace.value?.id ?? (isOpeningWorkspace.value ? undefined : identity);
  });
}

function useLastSidebarScope(): Ref<SidebarScope | undefined> {
  return useState("sidebar-last-scope", readLastSidebarScope);
}
