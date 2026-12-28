import type { components } from "~/generated/api";

export type WorkItemQueryBody = components["schemas"]["WorkItemServiceQueryWorkItemsBody"];
type QueryAnswer = components["schemas"]["v1QueryWorkItemsResponse"];

/**
 * Returns what asks the API for work items. Every list of them loads through it. `fixed` is a condition of the
 * page beside the filter of the user. When the user may view its field nowhere, there is nothing to find.
 */
export function useWorkItemQuery(
  workspaceId: string,
  fixed?: WorkItemCondition,
): (body: WorkItemQueryBody) => Promise<QueryAnswer> {
  const { $api } = useNuxtApp();
  const params = { path: { workspaceId } };

  function send(body: WorkItemQueryBody): Promise<QueryAnswer> {
    return unwrap($api.POST("/api/v1/workspaces/{workspaceId}/work-item-query", { params, body }));
  }

  if (!fixed) return send;
  return async (body) => {
    try {
      return await send({ ...body, filter: addFixedCondition(fixed, body.filter) });
    } catch (refusal) {
      if (isFixedConditionRefused(refusal)) return { items: [], total: 0, groups: [] };
      throw refusal;
    }
  };
}
