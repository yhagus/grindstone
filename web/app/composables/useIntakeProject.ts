const PROJECT_ID = /^[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}$/i;

interface IntakeProject {
  /** `undefined` until it is known, and when the address leads nowhere. */
  project: ComputedRef<PlanningProject | undefined>;
  isLoading: ComputedRef<boolean>;
}

/**
 * The project with the ID that `readAddress` gives, for somebody who may only use its intake: the API tells
 * them no more than their permissions there. Nothing is loaded while `readAddress` gives none.
 */
export function useIntakeProject(
  workspaceId: string,
  readAddress: () => string | undefined,
): IntakeProject {
  const { $api } = useNuxtApp();
  const profile = useLoadedProfile();
  const projectId = computed(() => {
    const address = readAddress();
    return address && PROJECT_ID.test(address) ? address.toLowerCase() : undefined;
  });

  const { data, status } = useAsyncData(
    () => `workspace:${workspaceId}:intake-project:${projectId.value ?? "none"}`,
    async (): Promise<PlanningProject | undefined> => {
      const [id, userId] = [projectId.value, profile.value?.id];
      if (!id || !userId) return undefined;
      const { permissions } = await unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/members/{userId}/effective-permissions", {
          params: {
            path: { workspaceId, userId },
            query: { resourceKind: "project", resourceId: id },
          },
        }),
      );
      const held = permissions
        .filter(({ target, state }) => target === "" && state === "ALLOWED")
        .map(({ name }) => name);
      return { id, permissions: held };
    },
    { watch: [() => profile.value?.id] },
  );

  return {
    project: computed(() => (data.value?.id === projectId.value ? data.value : undefined)),
    isLoading: computed(() => projectId.value !== undefined && status.value === "pending"),
  };
}
