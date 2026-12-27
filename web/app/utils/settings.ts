/** A sidebar outside any workspace. It stays on this device. */
type DashboardSidebar = Pick<AccountSettings<SidebarState>, "values" | "change">;

/** What users set up for themselves, on this device and on their account. */
export interface Settings {
  /** The sign-in that the settings belong to, except for `devicePreferences`. */
  sessionId: Ref<string | undefined>;
  /** What this sign-in acts under. `undefined` while the API has not told. */
  activeIdentity: Ref<SessionIdentity | undefined>;
  devicePreferences: StoredValue<Preferences>;
  accountPreferences: AccountSettings<Preferences>;
  dashboardSidebars: Record<DashboardIdentity, DashboardSidebar>;
  /** By the ID of the workspace. */
  workspaceSidebars: ReadonlyMap<string, AccountSettings<SidebarState>>;
  /** Adds the sidebar of the workspace, unless it is there already. */
  openWorkspaceSidebar(workspaceId: string): AccountSettings<SidebarState>;
  /** Everything that follows the account. */
  accountSettings: ComputedRef<AccountSettings<object>[]>;
}

/**
 * Starts from what this device knows. The client may be missing until the first request. `onPinsRefused` is
 * called when the API did not take what the user added to the favorites of a workspace.
 */
export function createSettings(
  getApi: () => ApiClient,
  onPinsRefused: (workspaceId: string) => void,
): Settings {
  const sessionId = shallowRef(readOpenSessionId());
  const activeIdentity = shallowRef<SessionIdentity>();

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
      // The API refuses them to every other identity.
      isAccepted: () => !activeIdentity.value || activeIdentity.value === "staff",
      fields: SIDEBAR_FIELDS,
      readFields: readSidebar,
      fallback: () => DEFAULT_SIDEBAR,
      requestValues: () => unwrap(getApi().GET(path, { params })),
      requestChange: (body) => unwrap(getApi().PATCH(path, { params, body, keepalive: true })),
      adaptRefused(refused, before, current) {
        if (!refused.favorites) return {};
        const { favorites, lacksNewPins } = adaptFavorites(refused.favorites, before, current);
        if (lacksNewPins) onPinsRefused(workspaceId);
        return { favorites };
      },
    });
    workspaceSidebars.set(workspaceId, sidebar);
    return sidebar;
  }

  return {
    sessionId,
    activeIdentity,
    devicePreferences,
    accountPreferences,
    dashboardSidebars: {
      staff: createDashboardSidebar("staff", sessionId),
      administrator: createDashboardSidebar("administrator", sessionId),
    },
    workspaceSidebars,
    openWorkspaceSidebar,
    accountSettings: computed(() => [accountPreferences, ...workspaceSidebars.values()]),
  };
}

/** Like the copies of the account, it counts for one sign-in only and is removed when that ends. */
function createDashboardSidebar(
  identity: DashboardIdentity,
  sessionId: Readonly<Ref<string | undefined>>,
): DashboardSidebar {
  const stored = createStoredValue(`${ACCOUNT_COPY_PREFIX}sidebar:${identity}`, (value) => {
    const { sessionId: owner, sidebar } = toRecord(value);
    return { sessionId: owner, sidebar: { ...DEFAULT_SIDEBAR, ...readSidebar(sidebar) } };
  });

  function ownSidebar(latest: { sessionId: unknown; sidebar: SidebarState }): SidebarState {
    return latest.sessionId === sessionId.value ? latest.sidebar : DEFAULT_SIDEBAR;
  }

  return {
    values: computed(() => ownSidebar(stored.current.value)),
    change(changes) {
      stored.update((latest) => ({
        sessionId: sessionId.value,
        sidebar: { ...ownSidebar(latest), ...changes },
      }));
    },
  };
}
