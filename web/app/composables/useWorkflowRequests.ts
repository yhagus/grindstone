import type { components } from "~/generated/api";

interface WorkflowRequests {
  /** One page of the workflows by name. */
  loadWorkflows(query: {
    page: number;
    limit?: number;
  }): Promise<components["schemas"]["v1ListWorkflowsResponse"]>;
  loadWorkflow(workflowId: string): Promise<Workflow>;
  /** The workflow that counts in a list. Whoever reaches the list may ask, also without `loadWorkflow`. */
  loadListWorkflow(listId: string): Promise<ListWorkflow>;
  createWorkflow(details: WorkflowDetails, statuses: WorkflowStatusContent[]): Promise<Workflow>;
  deleteWorkflow(workflowId: string): Promise<void>;
  /** This and the changes below start from `workflow` as it is there, and answer the whole one after it. */
  changeDetails(workflow: Workflow, edits: Partial<WorkflowSettings>): Promise<Workflow>;
  /** Adds a status as the last one. */
  addStatus(workflow: Workflow, content: WorkflowStatusContent): Promise<Workflow>;
  changeStatus(
    workflow: Workflow,
    statusId: string,
    edits: Partial<WorkflowStatusContent>,
  ): Promise<Workflow>;
  arrangeStatuses(workflow: Workflow, statusIds: string[]): Promise<Workflow>;
  /** No role has the new transition, not even a preset. */
  addTransition(workflow: Workflow, ends: TransitionEnds): Promise<Workflow>;
  /** Takes the transition from every role too. It succeeds as well when the transition is gone already. */
  deleteTransition(workflow: Workflow, transitionId: string): Promise<Workflow>;
  /** Replaces all requirements of a transition. */
  changeRequirements(
    workflow: Workflow,
    transitionId: string,
    requirements: RequirementContent[],
  ): Promise<Workflow>;
  /** What removing the statuses would touch. It changes nothing. */
  previewRetirement(workflowId: string, statusIds: string[]): Promise<WorkflowImpact>;
  /**
   * Removes all `statuses` with their transitions, or none, and moves their work items. `impactRevision` is
   * that of the impact that the user confirmed.
   */
  retireStatuses(
    workflow: Workflow,
    impactRevision: string,
    statuses: RetiredStatus[],
  ): Promise<Workflow>;
  /** What another default workflow for a project would touch. An empty `workflowId` stands for none. */
  loadProjectImpact(projectId: string, workflowId: string): Promise<WorkflowImpact>;
  /** The same for a list. With an empty `workflowId` it follows its project. */
  loadListImpact(listId: string, workflowId: string): Promise<WorkflowImpact>;
  /** Judges a work item that exists only in the request. It stores nothing. */
  checkTransition(workflowId: string, proposed: ProposedTransition): Promise<TransitionCheck>;
  loadTransitionGrants(workflowId: string): Promise<TransitionGrants>;
  /** Makes all `changes` or none. */
  changeTransitionGrants(
    workflowId: string,
    changes: TransitionGrantChange[],
  ): Promise<TransitionGrants>;
}

/** Reads and changes the workflows of a workspace. Make the changes of an open one with `useWorkflow()`. */
export function useWorkflowRequests(workspaceId: string): WorkflowRequests {
  const { $api } = useNuxtApp();

  function loadWorkflow(workflowId: string): Promise<Workflow> {
    const params = { path: { workspaceId, workflowId } };
    return unwrap($api.GET("/api/v1/workspaces/{workspaceId}/workflows/{workflowId}", { params }));
  }

  return {
    loadWorkflows(query) {
      const params = { path: { workspaceId }, query };
      return unwrap($api.GET("/api/v1/workspaces/{workspaceId}/workflows", { params }));
    },
    loadWorkflow,
    loadListWorkflow(listId) {
      const params = { path: { workspaceId, listId } };
      return unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/lists/{listId}/workflow", { params }),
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
    addTransition({ id, updatedAt }, ends) {
      const params = { path: { workspaceId, workflowId: id } };
      const body = { ...ends, updatedAt };
      const path = "/api/v1/workspaces/{workspaceId}/workflows/{workflowId}/transitions";
      return unwrap($api.POST(path, { params, body }));
    },
    async deleteTransition({ id }, transitionId) {
      const params = { path: { workspaceId, workflowId: id, transitionId } };
      const path =
        "/api/v1/workspaces/{workspaceId}/workflows/{workflowId}/transitions/{transitionId}";
      try {
        await unwrap($api.DELETE(path, { params }));
      } catch (error) {
        if (!isRefusal(error, "NOT_FOUND")) throw error;
      }
      return loadWorkflow(id);
    },
    changeRequirements({ id, updatedAt }, transitionId, requirements) {
      const params = { path: { workspaceId, workflowId: id, transitionId } };
      const body = { requirements, updatedAt };
      const path =
        "/api/v1/workspaces/{workspaceId}/workflows/{workflowId}/transitions/{transitionId}/requirements";
      return unwrap($api.PUT(path, { params, body }));
    },
    previewRetirement(workflowId, statusIds) {
      const params = { path: { workspaceId, workflowId } };
      const path = "/api/v1/workspaces/{workspaceId}/workflows/{workflowId}/retirement-preview";
      return unwrap($api.POST(path, { params, body: { statusIds } }));
    },
    retireStatuses({ id, updatedAt }, impactRevision, statuses) {
      const params = { path: { workspaceId, workflowId: id } };
      const body = { updatedAt, impactRevision, statuses };
      const path = "/api/v1/workspaces/{workspaceId}/workflows/{workflowId}/retirement";
      return unwrap($api.POST(path, { params, body }));
    },
    loadProjectImpact(projectId, workflowId) {
      const params = { path: { workspaceId, projectId }, query: { workflowId } };
      const path = "/api/v1/workspaces/{workspaceId}/projects/{projectId}/workflow-impact";
      return unwrap($api.GET(path, { params }));
    },
    loadListImpact(listId, workflowId) {
      const params = { path: { workspaceId, listId }, query: { workflowId } };
      const path = "/api/v1/workspaces/{workspaceId}/lists/{listId}/workflow-impact";
      return unwrap($api.GET(path, { params }));
    },
    checkTransition(workflowId, proposed) {
      const params = { path: { workspaceId, workflowId } };
      const path = "/api/v1/workspaces/{workspaceId}/workflows/{workflowId}/transition-checks";
      return unwrap($api.POST(path, { params, body: proposed }));
    },
    loadTransitionGrants(workflowId) {
      const params = { path: { workspaceId, workflowId } };
      const path = "/api/v1/workspaces/{workspaceId}/workflows/{workflowId}/grants";
      return unwrap($api.GET(path, { params }));
    },
    changeTransitionGrants(workflowId, changes) {
      const params = { path: { workspaceId, workflowId } };
      const path = "/api/v1/workspaces/{workspaceId}/workflows/{workflowId}/grants";
      return unwrap($api.PUT(path, { params, body: { changes } }));
    },
  };
}
