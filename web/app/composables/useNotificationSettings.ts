interface LoadedNotificationSettings {
  /** `undefined` until they are loaded. */
  settings: ComputedRef<NotificationSettings | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The settings stay when it gives no verdict. */
  reload(): Promise<void>;
  /** Changes the parts that `change` names, and shows the settings after that. */
  saveWorkspace(change: NotificationSettingsChange): Promise<void>;
  /**
   * Changes the groups of events that `edits` names for one project, and shows the settings after that.
   * `null` makes a group follow the whole workspace.
   */
  saveProject(projectId: string, edits: Partial<ProjectDeliveries>): Promise<void>;
  /** Makes the whole project follow the workspace, and shows the settings after that. */
  removeProject(projectId: string): Promise<void>;
}

/** How the signed-in user hears of events in the workspace. */
export function useNotificationSettings(workspaceId: string): LoadedNotificationSettings {
  const { $api } = useNuxtApp();
  const path = "/api/v1/workspaces/{workspaceId}/notification-settings";
  const params = { path: { workspaceId } };

  const { answer, failure, reload, show } = useSharedAnswer(
    `workspace:${workspaceId}:notification-settings`,
    () => unwrap($api.GET(path, { params })),
  );

  /** The hours are in the time zone of the device, unless the user prefers another one. */
  function change(changes: NotificationSettingsChange): Promise<NotificationSettings> {
    const body = { ...changes, timeZone: readDeviceTimeZone() };
    return unwrap($api.PATCH(path, { params, body }));
  }

  function replaceProject(
    projectId: string,
    events: EventDelivery[],
  ): Promise<NotificationSettings> {
    const place = { path: { workspaceId, projectId } };
    return unwrap($api.PUT(`${path}/projects/{projectId}`, { params: place, body: { events } }));
  }

  return {
    settings: answer,
    failure,
    reload,
    async saveWorkspace(changes) {
      await show(await change(changes));
    },
    async saveProject(projectId, edits) {
      // The API replaces every choice for the project, so what another device changed meanwhile has to
      // go along. This answers with it, and the time zone cannot go with the choices themselves.
      const { projects } = await change({});
      const stored = projects.find((project) => project.projectId === projectId)?.events ?? [];
      const events = listEventDeliveries({ ...readProjectDeliveries(stored), ...edits });
      await show(await replaceProject(projectId, events));
    },
    async removeProject(projectId) {
      await show(await replaceProject(projectId, []));
    },
  };
}
