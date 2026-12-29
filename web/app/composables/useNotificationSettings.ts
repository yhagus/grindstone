interface LoadedNotificationSettings {
  /** `undefined` until they are loaded. */
  settings: ComputedRef<NotificationSettings | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The settings stay when it gives no verdict. */
  reload(): Promise<void>;
  /** Makes the edit in the choices that are stored now, and shows the settings after that. */
  saveWorkspace(edit: AppliedEdit<WorkspaceChoices>): Promise<void>;
  /** The same for one project. `null` makes a group of events follow the whole workspace. */
  saveProject(projectId: string, edit: AppliedEdit<ProjectDeliveries>): Promise<void>;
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
    load,
  );

  function load(): Promise<NotificationSettings> {
    return unwrap($api.GET(path, { params }));
  }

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
    async saveWorkspace(edit) {
      // The API takes all channels of an event and both quiet hours at once, so what another device
      // changed meanwhile has to go along. It is shown at once, for the case that the change fails.
      const current = await load();
      await show(current);
      const stored = readWorkspaceChoices(current);
      await show(await change(toSettingsChange(stored, edit(stored))));
    },
    async saveProject(projectId, edit) {
      // The API replaces every choice for the project, so what another device changed meanwhile has to
      // go along. This answers with it, and the time zone cannot go with the choices themselves.
      const current = await change({});
      await show(current);
      const stored = current.projects.find((project) => project.projectId === projectId);
      const wanted = edit(readProjectDeliveries(stored?.events ?? []));
      await show(await replaceProject(projectId, listEventDeliveries(wanted)));
    },
    async removeProject(projectId) {
      await show(await replaceProject(projectId, []));
    },
  };
}
