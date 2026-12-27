import type { components } from "~/generated/api";

type Workspace = components["schemas"]["v1WorkspaceView"];
type EffectivePermissions = components["schemas"]["v1EffectivePermissionsView"];

interface WorkspacePermissions {
  /** Whether the user has the permission in the whole workspace. `false` until the API has said so. */
  can(permission: WorkspacePermission): boolean;
  /** The permissions that `can` confirms. */
  permissions: ComputedRef<WorkspacePermission[]>;
  /** Whether the user is the owner, which is separate from every permission. */
  isOwner: ComputedRef<boolean>;
  userId: ComputedRef<string | undefined>;
  isLoaded: ComputedRef<boolean>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The permissions stay while this runs, and when the API gives no verdict. */
  reload(): Promise<void>;
}

/**
 * What the signed-in user may do in the open workspace. Everyone who calls this for the same workspace
 * shares one answer, which `[workspace].vue` keeps up to date. It only decides what a page offers: the
 * API checks every request itself. Without a workspace, nothing is loaded.
 */
export function useWorkspacePermissions(
  workspace: MaybeRefOrGetter<Workspace | undefined>,
): WorkspacePermissions {
  const { $api } = useNuxtApp();
  const { data: profile, error: profileError, refresh: refreshProfile } = useProfile();
  const workspaceId = computed(() => toValue(workspace)?.id);
  const userId = computed(() => profile.value?.id);

  const { data, error, refresh } = useAsyncData(
    () => `workspace:${workspaceId.value ?? "none"}:own-permissions`,
    async (): Promise<EffectivePermissions | undefined> => {
      if (!workspaceId.value || !userId.value) return undefined;
      const params = {
        path: { workspaceId: workspaceId.value, userId: userId.value },
        query: { resourceKind: "workspace", resourceId: workspaceId.value },
      } as const;
      try {
        return await unwrap(
          $api.GET("/api/v1/workspaces/{workspaceId}/members/{userId}/effective-permissions", {
            params,
          }),
        );
      } catch (failure) {
        const known = own.value;
        if (known && !isVerdict(failure)) return known;
        throw failure;
      }
    },
    {
      dedupe: "defer",
      enabled: () => Boolean(workspaceId.value && userId.value),
      watch: [userId],
    },
  );

  // Nuxt keeps the answer for the previous workspace until the next one arrives.
  const own = computed(() =>
    data.value?.resourceId === workspaceId.value && data.value?.userId === userId.value
      ? data.value
      : undefined,
  );
  const permissions = computed(() =>
    (own.value?.permissions ?? [])
      .filter(({ target, state }) => target === "" && state === "ALLOWED")
      .map(({ name }) => name),
  );

  return {
    can: (permission) => permissions.value.includes(permission),
    permissions,
    isOwner: computed(() => {
      const ownerId = toValue(workspace)?.ownerId;
      return ownerId !== undefined && ownerId === userId.value;
    }),
    userId,
    isLoaded: computed(() => own.value !== undefined),
    failure: computed(() => (own.value ? undefined : (profileError.value ?? error.value)?.cause)),
    async reload() {
      if (!userId.value) return refreshProfile();
      // An answer that is on its way may be from before the permissions changed.
      await refresh({ dedupe: "cancel" });
    },
  };
}
