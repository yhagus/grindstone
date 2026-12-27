/** What users set up for themselves, on this device and on their account. */
export interface Settings {
  /** The sign-in that the settings of the account belong to. */
  sessionId: Ref<string | undefined>;
  devicePreferences: StoredValue<Preferences>;
  accountPreferences: AccountSettings<Preferences>;
  dashboardSidebars: Record<DashboardIdentity, StoredValue<SidebarState>>;
  /** By the ID of the workspace. */
  workspaceSidebars: ReadonlyMap<string, AccountSettings<SidebarState>>;
  /** Adds the sidebar of the workspace, unless it is there already. */
  openWorkspaceSidebar(workspaceId: string): AccountSettings<SidebarState>;
  /** Everything that follows the account. */
  accountSettings: ComputedRef<AccountSettings<object>[]>;
}

/** Starts from what this device knows. The client may be missing until the first request. */
export function createSettings(getApi: () => ApiClient): Settings {
  const sessionId = shallowRef(readOpenSessionId());

  const devicePreferences = createStoredValue<Preferences>(DEVICE_PREFERENCES_KEY, (stored) => ({
    ...DEFAULT_PREFERENCES,
    ...readPreferences(stored),
  }));
  const accountPreferences = createAccountSettings<Preferences>({
    name: ACCOUNT_PREFERENCES_NAME,
    sessionId,
    fields: PREFERENCE_FIELDS,
    readFields: readPreferences,
    fallback: () => devicePreferences.current.value,
    requestValues: () => unwrap(getApi().GET("/api/v1/auth/me/preferences")),
    // `keepalive` lets a request arrive although the user has left the page.
    requestChange: (body) =>
      unwrap(getApi().PATCH("/api/v1/auth/me/preferences", { body, keepalive: true })),
  });

  const workspaceSidebars = shallowReactive(new Map<string, AccountSettings<SidebarState>>());

  function openWorkspaceSidebar(workspaceId: string): AccountSettings<SidebarState> {
    const known = workspaceSidebars.get(workspaceId);
    if (known) return known;

    const path = "/api/v1/workspaces/{workspaceId}/navigation";
    const params = { path: { workspaceId } };
    const sidebar = createAccountSettings<SidebarState>({
      name: `sidebar:${workspaceId}`,
      sessionId,
      fields: SIDEBAR_FIELDS,
      readFields: readSidebar,
      fallback: () => DEFAULT_SIDEBAR,
      requestValues: () => unwrap(getApi().GET(path, { params })),
      requestChange: (body) => unwrap(getApi().PATCH(path, { params, body, keepalive: true })),
      adaptRefused: adaptFavorites,
    });
    workspaceSidebars.set(workspaceId, sidebar);
    return sidebar;
  }

  return {
    sessionId,
    devicePreferences,
    accountPreferences,
    dashboardSidebars: {
      staff: createDashboardSidebar("staff"),
      administrator: createDashboardSidebar("administrator"),
    },
    workspaceSidebars,
    openWorkspaceSidebar,
    accountSettings: computed(() => [accountPreferences, ...workspaceSidebars.values()]),
  };
}

function createDashboardSidebar(identity: DashboardIdentity): StoredValue<SidebarState> {
  return createStoredValue(`sidebar:${identity}`, (stored) => ({
    ...DEFAULT_SIDEBAR,
    ...readSidebar(stored),
  }));
}
