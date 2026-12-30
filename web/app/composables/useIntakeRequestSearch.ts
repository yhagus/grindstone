import { refDebounced } from "@vueuse/core";

/** How many milliseconds without another key pass before the search starts. */
const TYPING_PAUSE = 300;
/** How many requests are offered at once. */
const MATCHES_AT_ONCE = 10;

interface IntakeRequestSearch {
  /** What the user typed of the title. */
  text: Ref<string>;
  /** The first matches, the newest first. `undefined` until they are loaded. The previous ones of the project stay until then. */
  matches: ComputedRef<readonly IntakeRequestSummary[] | undefined>;
  /** How many there are, also those that are not in `matches`. */
  total: ComputedRef<number>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  reload(): Promise<void>;
}

/** Finds submitted requests of the project other than `leftOutId` by a part of the title, while the user types. */
export function useIntakeRequestSearch(
  workspaceId: string,
  projectId: Readonly<Ref<string>>,
  leftOutId: string,
): IntakeRequestSearch {
  const { $api } = useNuxtApp();
  const path = "/api/v1/workspaces/{workspaceId}/projects/{projectId}/intake-requests";
  const text = ref("");
  const query = refDebounced(
    computed(() => text.value.trim()),
    TYPING_PAUSE,
  );
  const { answer, failure, reload } = useSharedAnswer(
    () =>
      `workspace:${workspaceId}:project:${projectId.value}:intake-request-search:${query.value}`,
    async () => {
      const searchedId = projectId.value;
      const page = await unwrap(
        $api.GET(path, {
          params: {
            path: { workspaceId, projectId: searchedId },
            // One more, because the request that is left out can be among them.
            query: { query: query.value || undefined, limit: MATCHES_AT_ONCE + 1 },
          },
        }),
      );
      return { projectId: searchedId, page };
    },
  );
  /** The matches in another project are no use while those of this one are on their way. */
  const page = computed(() =>
    answer.value?.projectId === projectId.value ? answer.value.page : undefined,
  );
  const others = computed(() => page.value?.items.filter(({ id }) => id !== leftOutId));

  return {
    text,
    matches: computed(() => others.value?.slice(0, MATCHES_AT_ONCE)),
    total: computed(() => {
      if (!page.value || !others.value) return 0;
      return page.value.total - (page.value.items.length - others.value.length);
    }),
    failure,
    reload,
  };
}
