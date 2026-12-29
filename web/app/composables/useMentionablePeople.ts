import { watchDebounced } from "@vueuse/core";

import type { components, operations } from "~/generated/api";
import type { ApiClient } from "~/utils/api";

type MentionableMember = components["schemas"]["v1MentionableMember"];
type MentionableMembersQuery =
  operations["PageService_ListMentionableMembers"]["parameters"]["query"];

interface MentionablePeople {
  /** `undefined` until some are loaded. While the next ones load, those for what was typed before. */
  people: ComputedRef<readonly MentionableMember[] | undefined>;
  /** Whether the people for what is typed now are still to come. */
  isSearching: ComputedRef<boolean>;
  /** Why the last search failed. */
  failure: Readonly<ShallowRef<unknown>>;
}

/** How many milliseconds without another key pass before the search starts. */
const TYPING_PAUSE = 200;

/** Asks for a page of the members who can open the page of the workspace, by name. */
export function requestMentionableMembers(
  $api: ApiClient,
  workspaceId: string,
  pageId: string,
  query: MentionableMembersQuery,
) {
  const params = { path: { workspaceId, pageId }, query };
  return unwrap(
    $api.GET("/api/v1/workspaces/{workspaceId}/pages/{pageId}/mentionable-members", { params }),
  );
}

/**
 * Finds the first `limit` people whom somebody can mention on a page, by what `readText` returns: a part of the
 * name or email address.
 */
export function useMentionablePeople(
  workspaceId: string,
  pageId: string,
  readText: () => string,
  limit: number,
): MentionablePeople {
  const { $api } = useNuxtApp();
  const found = shallowRef<{ text: string; people: readonly MentionableMember[] }>();
  const failure = shallowRef<unknown>();

  async function search(): Promise<void> {
    const text = readText();
    try {
      const query = { query: text || undefined, limit };
      const { items } = await requestMentionableMembers($api, workspaceId, pageId, query);
      // An answer about something else that was typed can come later than the one about this.
      if (text !== readText()) return;
      found.value = { text, people: items };
      failure.value = undefined;
    } catch (error) {
      if (text === readText()) failure.value = error;
    }
  }

  void search();
  watchDebounced(readText, search, { debounce: TYPING_PAUSE });

  return {
    people: computed(() => found.value?.people),
    isSearching: computed(() => found.value?.text !== readText()),
    failure,
  };
}
