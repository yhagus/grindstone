import type { components } from "~/generated/api";

type Workspace = components["schemas"]["v1WorkspaceView"];

/** The workspace that the API found at `address`. */
interface AddressAnswer {
  address: string;
  workspace: Workspace;
}

interface WorkspaceAddress {
  /** The workspace at the address of the page, or `undefined` until the API names it. */
  workspace: ComputedRef<Workspace | undefined>;
  /** Nothing is there for this user. Whether the workspace exists stays unknown. */
  isUnavailable: ComputedRef<boolean>;
  /** Why the API could not be asked, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The workspace stays while this runs, and when the API gives no verdict. */
  reload(): Promise<void>;
  /** Shows what the API answered to a change. A new address then replaces the one of the page. */
  replaceWorkspace(changed: Workspace): void;
  /** Takes the workspace away at once, because the user lost it, and then asks the API whether that is so. */
  loseAccess(): Promise<void>;
}

/**
 * Finds the workspace that a page below `/[workspace]` is about. Everyone who calls this on the same
 * page shares one answer. Use only the ID of the workspace in further requests and cache keys,
 * because its address can change.
 */
export function useWorkspaceAddress(): WorkspaceAddress {
  const nuxtApp = useNuxtApp();
  const { $api, payload } = nuxtApp;
  const route = useRoute();
  const address = computed(() => String(route.params.workspace));

  /** The address of the workspace that the user lost while it was open. */
  const lostAddress = useState<string | undefined>("lost-workspace-address", () => undefined);

  async function ask(slug: string): Promise<AddressAnswer> {
    const params = { path: { slug } };
    const workspace = await unwrap($api.GET("/api/v1/workspace-addresses/{slug}", { params }));
    return { address: slug, workspace };
  }

  const { data, error, refresh } = useAsyncData(
    () => addressKey(address.value),
    async (): Promise<AddressAnswer> => {
      const slug = address.value;
      try {
        return await keepWithoutVerdict(ask(slug), () =>
          isAnswerFor(slug, data.value) ? data.value : undefined,
        );
      } catch (failure) {
        // Nuxt would keep the previous answer in its payload, also after the user lost access.
        delete payload.data[addressKey(slug)];
        throw failure;
      }
    },
    // The components of a page that opens during a check wait for its answer.
    { dedupe: "defer" },
  );

  // Nuxt keeps the answer for the previous address until the next one arrives. It still counts when
  // the address changed only because the workspace moved there.
  const workspace = computed(() => {
    const found = data.value;
    return isAnswerFor(address.value, found) ? found.workspace : undefined;
  });

  // The API refuses an address that no workspace can have as invalid.
  const isUnavailable = computed(
    () =>
      lostAddress.value === address.value ||
      isRefusal(error.value?.cause, "NOT_FOUND") ||
      isRefusal(error.value?.cause, "VALIDATION_FAILED"),
  );

  async function reload(): Promise<void> {
    // An answer that is on its way may be from before the user lost access.
    await refresh({ dedupe: "cancel" });
  }

  return {
    workspace,
    isUnavailable,
    failure: computed(() => (isUnavailable.value ? undefined : error.value?.cause)),
    reload,
    replaceWorkspace(changed) {
      data.value = { address: address.value, workspace: changed };
    },
    async loseAccess() {
      const lost = workspace.value;
      if (!lost) return;
      lostAddress.value = address.value;
      data.value = undefined;
      delete payload.data[addressKey(address.value)];
      // The pages are gone with the workspace. What they loaded goes too, with the answers on their way.
      await nextTick();
      nuxtApp.runWithContext(() => {
        clearNuxtData((key) => key.startsWith(`workspace:${lost.id}:`));
      });
      await reload();
      // From here on, the answer of the API says it.
      lostAddress.value = undefined;
    },
  };
}

function isAnswerFor(slug: string, answer: AddressAnswer | undefined): answer is AddressAnswer {
  return slug === answer?.address || slug === answer?.workspace.slug;
}

function addressKey(slug: string): string {
  return `workspace-address:${slug}`;
}
