import type { components } from "~/generated/api";

interface WorkflowRequests {
  /** One page of the workflows by name. */
  loadWorkflows(query: {
    page: number;
    limit?: number;
  }): Promise<components["schemas"]["v1ListWorkflowsResponse"]>;
  loadWorkflow(workflowId: string): Promise<Workflow>;
  createWorkflow(details: WorkflowDetails, statuses: WorkflowStatusContent[]): Promise<Workflow>;
  deleteWorkflow(workflowId: string): Promise<void>;
  /** This and the changes below start from `workflow` as it is there, and answer the whole one after it. */
  changeDetails(workflow: Workflow, edits: Partial<WorkflowDetails>): Promise<Workflow>;
  /** Adds a status as the last one. */
  addStatus(workflow: Workflow, content: WorkflowStatusContent): Promise<Workflow>;
  changeStatus(
    workflow: Workflow,
    statusId: string,
    edits: Partial<WorkflowStatusContent>,
  ): Promise<Workflow>;
  arrangeStatuses(workflow: Workflow, statusIds: string[]): Promise<Workflow>;
}

/** Reads and changes the workflows of a workspace. Make the changes of an open one with `useWorkflow()`. */
export function useWorkflowRequests(workspaceId: string): WorkflowRequests {
  const { $api } = useNuxtApp();

  return {
    loadWorkflows(query) {
      const params = { path: { workspaceId }, query };
      return unwrap($api.GET("/api/v1/workspaces/{workspaceId}/workflows", { params }));
    },
    loadWorkflow(workflowId) {
      const params = { path: { workspaceId, workflowId } };
      return unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/workflows/{workflowId}", { params }),
      );
    },
    createWorkflow(details, statuses) {
      const params = { path: { workspaceId } };
      const body = { ...details, statuses };
      return unwrap($api.POST("/api/v1/workspaces/{workspaceId}/workflows", { params, body }));
    },
    async deleteWorkflow(workflowId) {
      const params = { path: { workspaceId, workflowId } };
      await unwrap(
        $api.DELETE("/api/v1/workspaces/{workspaceId}/workflows/{workflowId}", { params }),
      );
    },
    changeDetails({ id, updatedAt }, edits) {
      const params = { path: { workspaceId, workflowId: id } };
      const body = { ...edits, updatedAt };
      return unwrap(
        $api.PATCH("/api/v1/workspaces/{workspaceId}/workflows/{workflowId}", { params, body }),
      );
    },
    addStatus({ id, updatedAt }, content) {
      const params = { path: { workspaceId, workflowId: id } };
      const body = { ...content, updatedAt };
      const path = "/api/v1/workspaces/{workspaceId}/workflows/{workflowId}/statuses";
      return unwrap($api.POST(path, { params, body }));
    },
    changeStatus({ id, updatedAt }, statusId, edits) {
      const params = { path: { workspaceId, workflowId: id, statusId } };
      const body = { ...edits, updatedAt };
      const path = "/api/v1/workspaces/{workspaceId}/workflows/{workflowId}/statuses/{statusId}";
      return unwrap($api.PATCH(path, { params, body }));
    },
    arrangeStatuses({ id, updatedAt }, statusIds) {
      const params = { path: { workspaceId, workflowId: id } };
      const body = { ids: statusIds, updatedAt };
      const path = "/api/v1/workspaces/{workspaceId}/workflows/{workflowId}/status-order";
      return unwrap($api.PUT(path, { params, body }));
    },
  };
}
