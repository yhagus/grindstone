interface LoadedIntakeForm {
  /** `undefined` until it is loaded. */
  form: ComputedRef<IntakeForm | undefined>;
  /** Nothing is there for this user. Whether the form exists stays unknown. */
  isUnavailable: ComputedRef<boolean>;
  /** Why the API could not be asked, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The form stays when it gives no verdict. */
  reload(): Promise<void>;
  /** Shows the form as a change left it. */
  show(current: IntakeForm): Promise<void>;
  /** Asks the API without showing the answer. */
  load(): Promise<IntakeForm>;
  change(updatedAt: string, edits: IntakeFormEdits): Promise<IntakeForm>;
  archive(updatedAt: string): Promise<IntakeForm>;
  unarchive(updatedAt: string): Promise<IntakeForm>;
  /** Makes a request. The same `requestKey` answers with the request that it already made. */
  request(body: NewIntakeRequest): Promise<IntakeRequest>;
  /** Who can use the form without an account. */
  publication: Publication;
}

/** One intake form of a project. Everyone who calls this for the same one shares the answer. */
export function useIntakeForm(
  workspaceId: string,
  projectId: string,
  formId: string,
): LoadedIntakeForm {
  const { $api } = useNuxtApp();
  const path = "/api/v1/workspaces/{workspaceId}/projects/{projectId}/intake-forms/{formId}";
  const params = { path: { workspaceId, projectId, formId } };

  function load(): Promise<IntakeForm> {
    return unwrap($api.GET(path, { params }));
  }

  const { answer, failure, reload, show } = useSharedAnswer(
    `workspace:${workspaceId}:intake-form:${formId}`,
    load,
  );
  const isUnavailable = computed(() => isUnavailableAddress(failure.value));

  return {
    form: answer,
    isUnavailable,
    failure: computed(() => (isUnavailable.value ? undefined : failure.value)),
    reload,
    show,
    load,
    change: (updatedAt, edits) =>
      unwrap($api.PATCH(path, { params, body: { ...edits, updatedAt } })),
    archive: (updatedAt) => unwrap($api.POST(`${path}/archive`, { params, body: { updatedAt } })),
    unarchive: (updatedAt) =>
      unwrap($api.POST(`${path}/unarchive`, { params, body: { updatedAt } })),
    request: (body) => unwrap($api.POST(`${path}/requests`, { params, body })),
    publication: {
      state: computed(() => answer.value?.publication),
      failure,
      reload,
      publish: async () => show(await unwrap($api.POST(`${path}/publish`, { params }))),
      withdraw: async () => show(await unwrap($api.POST(`${path}/withdraw`, { params }))),
      listHistory: () => unwrap($api.GET(`${path}/publications`, { params })),
    },
  };
}
