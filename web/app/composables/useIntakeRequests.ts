const REQUESTS_PER_PAGE = 20;

interface IntakeRequestQuery {
  /** Only those of one form. */
  formId?: string;
  /** Only those of the user, also of somebody who may not review any. */
  isMine?: boolean;
}

/** Returns a function that loads a page of the submitted requests of a project, the newest first. */
export function useIntakeRequests(
  workspaceId: string,
  projectId: string,
): (query: IntakeRequestQuery, page: number) => Promise<IntakeRequestPage> {
  const { $api } = useNuxtApp();
  const path = "/api/v1/workspaces/{workspaceId}/projects/{projectId}/intake-requests";

  return ({ formId, isMine }, page) => {
    const query = { formId, mine: isMine, page, limit: REQUESTS_PER_PAGE };
    return unwrap($api.GET(path, { params: { path: { workspaceId, projectId }, query } }));
  };
}
