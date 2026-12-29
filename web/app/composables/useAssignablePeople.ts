import { customFieldMessages } from "~/messages/customFields";

interface NamedPerson {
  id: string;
  name: string;
}

interface LoadedPeople {
  /** `undefined` until they are loaded. */
  people: ComputedRef<(NamedPerson & { email: string })[] | undefined>;
  /** Why nobody is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  reload(): Promise<void>;
}

interface AssignablePeople extends LoadedPeople {
  /**
   * The text of everybody in `chosenIds` and of each person on offer, by their ID. Somebody chosen can
   * have lost access or left the workspace since, and whoever sees that can take them out. `known` has
   * names for them.
   */
  nameOptions(chosenIds: readonly string[], known?: readonly NamedPerson[]): Record<string, string>;
}

/**
 * The people who could be assigned to a work item in the list, also after that became another one. Without a
 * list from the start, as in the settings of a project, every member of the workspace.
 */
export function useAssignablePeople(
  workspaceId: string,
  readListId: () => string | undefined,
): AssignablePeople {
  return useNamedOptions(
    readListId()
      ? useAssignableMembers(workspaceId, () => readListId() ?? "")
      : useEveryMember(workspaceId),
  );
}

/** The people to whom a comment at the place could be assigned: on a page, those who can open it. */
export function usePeopleForComment(readPlace: () => MentionPlace): AssignablePeople {
  const { workspaceId, pageId } = readPlace();
  return pageId
    ? useNamedOptions(usePageMembers(workspaceId, pageId))
    : useAssignablePeople(workspaceId, () => readPlace().listId);
}

function useNamedOptions(loaded: LoadedPeople): AssignablePeople {
  const messages = useMessages(customFieldMessages);
  return {
    ...loaded,
    nameOptions(chosenIds, known = []) {
      const names = new Map(chosenIds.map((id) => [id, messages.value.value.unknownPerson]));
      for (const { id, name } of known) {
        if (names.has(id)) names.set(id, name);
      }
      for (const { id, name, email } of loaded.people.value ?? []) {
        names.set(id, `${name} (${email})`);
      }
      return Object.fromEntries(names);
    },
  };
}

function useAssignableMembers(workspaceId: string, readListId: () => string): LoadedPeople {
  const { $api } = useNuxtApp();

  function loadPage(query: { page: number; limit: number }) {
    const params = { path: { workspaceId, listId: readListId() }, query };
    return unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/lists/{listId}/assignable-members", { params }),
    );
  }

  const { answer, failure, reload } = useSharedAnswer(
    () => `workspace:${workspaceId}:list:${readListId()}:assignable-members`,
    () => loadEveryPage(loadPage),
  );
  return { people: answer, failure, reload };
}

function usePageMembers(workspaceId: string, pageId: string): LoadedPeople {
  const { $api } = useNuxtApp();

  const { answer, failure, reload } = useSharedAnswer(
    `workspace:${workspaceId}:page:${pageId}:mentionable-members`,
    () => loadEveryPage((query) => requestMentionableMembers($api, workspaceId, pageId, query)),
  );
  return { people: answer, failure, reload };
}

function useEveryMember(workspaceId: string): LoadedPeople {
  const { data, error, refresh } = useWorkspaceMembers(workspaceId);
  return {
    people: computed(() => data.value?.map(({ user }) => user)),
    failure: computed(() => error.value?.cause),
    reload: () => refresh(),
  };
}
