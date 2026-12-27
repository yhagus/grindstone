/** The project that the API found at `address`. */
interface AddressAnswer {
  address: string;
  project: Project;
}

interface ProjectAddress {
  /** The project at the address of the page, or `undefined` until the API names it. */
  project: ComputedRef<Project | undefined>;
  /** Nothing is there for this user. Whether the project exists stays unknown. */
  isUnavailable: ComputedRef<boolean>;
  /** Why the API could not be asked, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  /** Asks the API again. The project stays while this runs, and when the API gives no verdict. */
  reload(): Promise<void>;
  /** Shows what the API answered to a change. A new identifier then replaces the one of the page. */
  replaceProject(changed: Project): void;
}

/**
 * Finds the project that a page below `/[workspace]/projects/[identifier]` is about, as
 * `useWorkspaceAddress()` does for its workspace. Everyone who calls this on the same page shares one
 * answer. Use only the ID of the project in further requests and cache keys, because its identifier can
 * change.
 */
export function useProjectAddress(workspaceId: string): ProjectAddress {
  const { $api, payload } = useNuxtApp();
  const route = useRoute();
  const address = computed(() => String(route.params.identifier).toUpperCase());

  function toKey(identifier: string): string {
    return `workspace:${workspaceId}:project-address:${identifier}`;
  }

  async function ask(identifier: string): Promise<AddressAnswer> {
    const params = { path: { workspaceId, identifier } };
    const project = await unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/project-addresses/{identifier}", { params }),
    );
    return { address: identifier, project };
  }

  const { data, error, refresh } = useAsyncData(
    () => toKey(address.value),
    async (): Promise<AddressAnswer> => {
      const identifier = address.value;
      try {
        return await keepWithoutVerdict(ask(identifier), () =>
          isAnswerFor(identifier, data.value) ? data.value : undefined,
        );
      } catch (failure) {
        // Nuxt would keep the previous answer in its payload, also after the user lost access.
        delete payload.data[toKey(identifier)];
        throw failure;
      }
    },
    // The components of a page that opens during a check wait for its answer.
    { dedupe: "defer" },
  );

  // Nuxt keeps the answer for the previous address until the next one arrives. It still counts when
  // the address changed only because the project has another identifier.
  const project = computed(() => {
    const found = data.value;
    return isAnswerFor(address.value, found) ? found.project : undefined;
  });

  // The API refuses an address that no project can have as invalid.
  const isUnavailable = computed(
    () =>
      isRefusal(error.value?.cause, "NOT_FOUND") ||
      isRefusal(error.value?.cause, "VALIDATION_FAILED") ||
      isRefusal(error.value?.cause, "BAD_REQUEST"),
  );

  return {
    project,
    isUnavailable,
    failure: computed(() => (isUnavailable.value ? undefined : error.value?.cause)),
    async reload() {
      // An answer that is on its way may be from before the user lost access.
      await refresh({ dedupe: "cancel" });
    },
    replaceProject(changed) {
      data.value = { address: address.value, project: changed };
    },
  };
}

function isAnswerFor(
  identifier: string,
  answer: AddressAnswer | undefined,
): answer is AddressAnswer {
  return identifier === answer?.address || identifier === answer?.project.identifier;
}
