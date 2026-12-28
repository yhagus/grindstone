import type { components } from "~/generated/api";

export type WorkItemQueryBody = components["schemas"]["WorkItemServiceQueryWorkItemsBody"];
type QueryAnswer = components["schemas"]["v1QueryWorkItemsResponse"];

/** Returns what asks the API for work items. Every layout loads through it. */
export function useWorkItemQuery(
  workspaceId: string,
): (body: WorkItemQueryBody) => Promise<QueryAnswer> {
  const { $api } = useNuxtApp();
  const params = { path: { workspaceId } };
  return (body) =>
    unwrap($api.POST("/api/v1/workspaces/{workspaceId}/work-item-query", { params, body }));
}
