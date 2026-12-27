import type { components } from "~/generated/api";

type Workspace = components["schemas"]["v1WorkspaceView"];

interface WorkspaceAddress {
  /** The workspace at the address of the page, or `undefined` until the API names it. */
  workspace: ComputedRef<Workspace | undefined>;
  /** Nothing is there for this user. Whether the workspace exists stays unknown. */
  isUnavailable: ComputedRef<boolean>;
  /** Why the API could not be asked, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  reload(): Promise<void>;
  /** Shows what the API answered to a change. A new address then replaces the one of the page. */
  replaceWorkspace(changed: Workspace): void;
}

/**
 * Finds the workspace that a page below `/[workspace]` is about. Everyone who calls this on the same
 * page shares one answer. Use only the ID of the workspace in further requests and cache keys,
 * because its address can change.
 */
export function useWorkspaceAddress(): WorkspaceAddress {
  const { $api, payload } = useNuxtApp();
  const route = useRoute();
  const address = computed(() => String(route.params.workspace));

  const { data, error, refresh } = useAsyncData(
    () => addressKey(address.value),
    async () => {
      const slug = address.value;
      const params = { path: { slug } };
      try {
        const workspace = await unwrap($api.GET("/api/v1/workspace-addresses/{slug}", { params }));
        return { address: slug, workspace };
      } catch (failure) {
        // Nuxt would keep the previous answer in its payload, also after the user lost access.
        delete payload.data[addressKey(slug)];
        throw failure;
      }
    },
  );

  // Nuxt keeps the answer for the previous address until the next one arrives. It still counts when
  // the address changed only because the workspace moved there.
  const workspace = computed(() => {
    const found = data.value;
    const isCurrent = address.value === found?.address || address.value === found?.workspace.slug;
    return isCurrent ? found?.workspace : undefined;
  });

  // The API refuses an address that no workspace can have as invalid.
  const isUnavailable = computed(
    () =>
      isRefusal(error.value?.cause, "NOT_FOUND") ||
      isRefusal(error.value?.cause, "VALIDATION_FAILED"),
  );

  return {
    workspace,
    isUnavailable,
    failure: computed(() => (isUnavailable.value ? undefined : error.value?.cause)),
    async reload() {
      await refresh();
    },
    replaceWorkspace(changed) {
      data.value = { address: address.value, workspace: changed };
    },
  };
}

function addressKey(slug: string): string {
  return `workspace-address:${slug}`;
}
