import type { components } from "~/generated/api";

type NewApprovalRequest = components["schemas"]["ApprovalServiceCreateApprovalRequestBody"];

export interface ApprovalCalls {
  /** The newest first. */
  loadRequests(query: {
    limit: number;
    cursor?: string;
  }): Promise<components["schemas"]["v1ListApprovalRequestsResponse"]>;
  loadRequest(requestId: string): Promise<ApprovalRequest>;
  /** The submissions with a number below `cursor`, the latest first. */
  loadSubmissions(
    requestId: string,
    query: { limit: number; cursor?: number },
  ): Promise<components["schemas"]["v1ListApprovalSubmissionsResponse"]>;
  /** Everybody whom the user can name as a reviewer now. */
  loadReviewers(): Promise<ApprovalOffer>;
  /** Without `steps` for a transition that brings its own, here and for another submission. */
  create(request: NewApprovalRequest): Promise<ApprovalRequest>;
  /** `submission` is the latest one that the user saw, here and below. */
  resubmit(
    requestId: string,
    submission: number,
    steps?: ApprovalStepDefinition[],
  ): Promise<ApprovalRequest>;
  decide(requestId: string, turn: ApprovalTurn, verdict: ApprovalVerdict): Promise<ApprovalRequest>;
  withdraw(requestId: string, submission: number): Promise<ApprovalRequest>;
}

/** Reads and changes the approval requests of a work item. */
export function useApprovalCalls(workspaceId: string, itemId: string): ApprovalCalls {
  const { $api } = useNuxtApp();
  const path = { workspaceId, itemId };
  const atRequest = (requestId: string) => ({ path: { ...path, requestId } });

  return {
    loadRequests(query) {
      return unwrap(
        $api.GET("/api/v1/workspaces/{workspaceId}/work-items/{itemId}/approval-requests", {
          params: { path, query },
        }),
      );
    },
    loadRequest(requestId) {
      return unwrap(
        $api.GET(
          "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/approval-requests/{requestId}",
          { params: atRequest(requestId) },
        ),
      );
    },
    loadSubmissions(requestId, query) {
      return unwrap(
        $api.GET(
          "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/approval-requests/{requestId}/submissions",
          { params: { ...atRequest(requestId), query } },
        ),
      );
    },
    async loadReviewers() {
      let roles: ApprovalOffer["roles"] = [];
      const people = await loadEveryPage(async (query) => {
        const page = await unwrap(
          $api.GET("/api/v1/workspaces/{workspaceId}/work-items/{itemId}/approval-reviewers", {
            params: { path, query },
          }),
        );
        // Every page has all of them.
        roles = page.roles;
        return { items: page.people, total: page.total };
      });
      return { people, roles };
    },
    create(body) {
      return unwrap(
        $api.POST("/api/v1/workspaces/{workspaceId}/work-items/{itemId}/approval-requests", {
          params: { path },
          body,
        }),
      );
    },
    resubmit(requestId, submission, steps) {
      return unwrap(
        $api.POST(
          "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/approval-requests/{requestId}/submissions",
          { params: atRequest(requestId), body: { submission, steps } },
        ),
      );
    },
    decide(requestId, turn, verdict) {
      return unwrap(
        $api.POST(
          "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/approval-requests/{requestId}/decisions",
          { params: atRequest(requestId), body: { ...turn, ...verdict } },
        ),
      );
    },
    withdraw(requestId, submission) {
      return unwrap(
        $api.PUT(
          "/api/v1/workspaces/{workspaceId}/work-items/{itemId}/approval-requests/{requestId}/withdrawal",
          { params: atRequest(requestId), body: { submission } },
        ),
      );
    },
  };
}
