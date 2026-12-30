/** How many requests are offered at once. */
const MATCHES_AT_ONCE = 10;

interface IntakeRequestSearch {
  /** What the user typed of the title. */
  text: Ref<string>;
  /** The first matches, the newest first. `undefined` until the requests are loaded. */
  matches: ComputedRef<readonly IntakeRequestSummary[] | undefined>;
  /** How many there are, also those that are not in `matches`. */
  total: ComputedRef<number>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  reload(): Promise<void>;
}

/** Finds submitted requests of a project by a part of the title. The API has no such search, so this reads them all. */
export function useIntakeRequestSearch(
  workspaceId: string,
  projectId: string,
  leftOutId: string,
): IntakeRequestSearch {
  const { $api } = useNuxtApp();
  const { locale } = useLocale();
  const path = "/api/v1/workspaces/{workspaceId}/projects/{projectId}/intake-requests";
  const params = { path: { workspaceId, projectId } };
  const { answer, failure, reload } = useSharedAnswer(
    `workspace:${workspaceId}:project:${projectId}:every-intake-request`,
    () => loadEveryPage((query) => unwrap($api.GET(path, { params: { ...params, query } }))),
  );
  const text = ref("");
  const found = computed(() => {
    const wanted = text.value.trim().toLocaleLowerCase(locale.value);
    return answer.value?.filter(
      ({ id, title }) => id !== leftOutId && title.toLocaleLowerCase(locale.value).includes(wanted),
    );
  });

  return {
    text,
    matches: computed(() => found.value?.slice(0, MATCHES_AT_ONCE)),
    total: computed(() => found.value?.length ?? 0),
    failure,
    reload,
  };
}
