/** What a list of work items asks for. */
interface AskedWorkItems {
  place: QueryPlace;
  /** A part of the title, or a key. */
  search: string;
  /** Whether to list the archived ones instead of the others. */
  isArchived: boolean;
  expression: WorkItemExpression | undefined;
  sorts: readonly WorkItemSort[];
}

interface WorkItemQuery {
  /** For `<PagedList>`. It is another function as soon as something else is asked. */
  load: ComputedRef<ReturnType<typeof createCursorPages<WorkItem>>>;
  /** Hand over what `<PagedList>` says in `failed`. */
  failure: ShallowRef<unknown>;
  /** What the API refused in the filter and the order, for `<WorkItemQueryControls>`. */
  problems: ComputedRef<QueryProblems | undefined>;
}

/**
 * Finds the work items that `readQuery` asks for, in pages. `fixed` is a condition of the page beside the filter
 * of the user. When the user may view its field nowhere, there is nothing to find.
 */
export function useWorkItemQuery(
  workspaceId: string,
  readQuery: () => AskedWorkItems,
  fixed?: WorkItemCondition,
): WorkItemQuery {
  const { $api } = useNuxtApp();
  const params = { path: { workspaceId } };
  const failure = shallowRef<unknown>();

  const load = computed(() => {
    const { place, search, isArchived, expression, sorts } = readQuery();
    const query = {
      ...place,
      query: search || undefined,
      archived: isArchived,
      filter: fixed ? addFixedCondition(fixed, expression) : expression,
      sorts: [...sorts],
      timeZone: readDeviceTimeZone(),
    };
    return createCursorPages<WorkItem>(async (part) => {
      const body = { ...query, ...part };
      try {
        return await unwrap(
          $api.POST("/api/v1/workspaces/{workspaceId}/work-item-query", { params, body }),
        );
      } catch (error) {
        if (fixed && isFixedConditionRefused(error)) return { items: [], total: 0 };
        throw error;
      }
    });
  });

  const problems = computed(() => {
    const found = readQueryProblems(failure.value);
    return found && fixed ? readProblemsBeside(found) : found;
  });

  return { load, failure, problems };
}
