import { useDebounceFn } from "@vueuse/core";

/** How many milliseconds without another key pass before the search starts. */
const TYPING_PAUSE = 300;
const MATCHES_AT_ONCE = 10;

interface WorkItemMatches {
  items: readonly WorkItem[];
  /** How many there are, also those that are not in `items`. */
  total: number;
}

interface WorkItemSearch {
  /** What the user typed. */
  text: Ref<string>;
  /** `undefined` before a search. The previous ones stay until the next arrive. */
  matches: Readonly<ShallowRef<WorkItemMatches | undefined>>;
  isSearching: Readonly<Ref<boolean>>;
  /** Why the last search failed. */
  failure: Readonly<ShallowRef<unknown>>;
  /** Searches without waiting for a pause. */
  searchNow(): Promise<void>;
}

/** Finds work items that the user may view by a part of the title or by the key, while they type. */
export function useWorkItemSearch(workspaceId: string): WorkItemSearch {
  const { $api } = useNuxtApp();
  const text = ref("");
  const matches = shallowRef<WorkItemMatches>();
  const isSearching = ref(false);
  const failure = shallowRef<unknown>();
  let lastRequest = 0;

  async function searchNow(): Promise<void> {
    lastRequest += 1;
    const request = lastRequest;
    const query = text.value.trim();
    failure.value = undefined;
    isSearching.value = query !== "";
    if (!query) {
      matches.value = undefined;
      return;
    }
    try {
      const params = { path: { workspaceId }, query: { query, limit: MATCHES_AT_ONCE } };
      const found = await unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/work-items", { params }),
      );
      if (request === lastRequest) matches.value = found;
    } catch (error) {
      if (request === lastRequest) failure.value = error;
    } finally {
      if (request === lastRequest) isSearching.value = false;
    }
  }

  const searchSoon = useDebounceFn(searchNow, TYPING_PAUSE);
  watch(text, () => void searchSoon());

  return { text, matches, isSearching, failure, searchNow };
}
