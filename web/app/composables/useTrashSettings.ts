import type { components } from "~/generated/api";

type TrashSettings = components["schemas"]["v1TrashSettings"];

/** How long a workspace keeps what was deleted. Every member may know that. */
export function useTrashSettings(workspaceId: string) {
  const { $api } = useNuxtApp();
  const params = { path: { workspaceId } };

  function load() {
    return unwrap($api.GET("/api/v1/workspaces/{workspaceId}/trash-settings", { params }));
  }

  const { data, error, refresh } = useAsyncData(
    `workspace:${workspaceId}:trash-settings`,
    (): Promise<TrashSettings> => keepWithoutVerdict(load(), () => data.value),
  );
  return { data, error, refresh };
}
