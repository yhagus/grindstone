const REQUESTS_PER_PAGE = 20;

interface IntakeRequestQuery {
  /** Only those of one form. */
  formId?: string;
  /** Only those of the user, also of somebody who may not review any. */
  isMine?: boolean;
  /** Only those whose status is of one of these kinds. Without any, all of them. */
  statuses?: readonly TriageKind[];
}

/** Returns a function that loads a page of the submitted requests of a project, the newest first. */
export function useIntakeRequests(
  workspaceId: string,
  projectId: string,
): (query: IntakeRequestQuery, page: number) => Promise<IntakeRequestPage> {
  const { $api } = useNuxtApp();
  const path = "/api/v1/workspaces/{workspaceId}/projects/{projectId}/intake-requests";

  return ({ formId, isMine, statuses }, page) => {
    const kinds = statuses && [...statuses];
    const query = { formId, mine: isMine, statuses: kinds, page, limit: REQUESTS_PER_PAGE };
    return unwrap($api.GET(path, { params: { path: { workspaceId, projectId }, query } }));
  };
}
