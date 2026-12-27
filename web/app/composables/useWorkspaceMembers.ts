import type { components } from "~/generated/api";

/** Somebody who belongs to a workspace, with their account. */
export type WorkspaceMember = components["schemas"]["v1MemberView"];

/** Every member of the workspace, which each of them may see. */
export function useWorkspaceMembers(workspaceId: string) {
  const { $api } = useNuxtApp();

  function load(query: { page: number; limit: number }) {
    const params = { path: { workspaceId }, query };
    return unwrap($api.GET("/api/v1/workspaces/{workspaceId}/members", { params }));
  }

  const { data, error, refresh } = useAsyncData(
    `workspace:${workspaceId}:every-member`,
    (): Promise<WorkspaceMember[]> => keepWithoutVerdict(loadEveryPage(load), () => data.value),
    { deep: false },
  );
  return { data, error, refresh };
}
