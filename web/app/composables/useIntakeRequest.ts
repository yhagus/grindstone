interface LoadedIntakeRequest {
  /** `undefined` until it is loaded. */
  request: ComputedRef<IntakeRequest | undefined>;
  /** Nothing is there for this user. Whether the request exists stays unknown. */
  isUnavailable: ComputedRef<boolean>;
  /** Why the API could not be asked, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The request stays when it gives no verdict. */
  reload(): Promise<void>;
  /** Hands over a request that waited for its files. Repeating this changes nothing. */
  submit(): Promise<void>;
  /** Gives the request another status. The API refuses it when `updatedAt` is no longer that of the request. */
  triage(decision: IntakeDecision): Promise<void>;
  /** Makes a work item of the request, or finds that somebody else did. */
  accept(values: IntakeAcceptanceValues & { updatedAt: string }): Promise<AcceptedIntake>;
}

/** One intake request. Everyone who calls this for the same one shares the answer. */
export function useIntakeRequest(workspaceId: string, requestId: string): LoadedIntakeRequest {
  const { $api } = useNuxtApp();
  const path = "/api/v1/workspaces/{workspaceId}/intake-requests/{requestId}";
  const params = { path: { workspaceId, requestId } };
  const { answer, failure, reload, show } = useSharedAnswer(
    `workspace:${workspaceId}:intake-request:${requestId}`,
    () => unwrap($api.GET(path, { params })),
  );
  const isUnavailable = computed(() => isUnavailableAddress(failure.value));

  return {
    request: answer,
    isUnavailable,
    failure: computed(() => (isUnavailable.value ? undefined : failure.value)),
    reload,
    async submit() {
      await show(await unwrap($api.POST(`${path}/submit`, { params })));
    },
    async triage(decision) {
      await show(await unwrap($api.POST(`${path}/triage`, { params, body: decision })));
    },
    async accept(values) {
      const accepted = await unwrap($api.POST(`${path}/accept`, { params, body: values }));
      await show(accepted.request);
      return accepted;
    },
  };
}
