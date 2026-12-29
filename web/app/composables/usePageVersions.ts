import type { components } from "~/generated/api";

interface PageVersionRequests {
  loadPage(page: number): Promise<components["schemas"]["v1ListPageVersionsResponse"]>;
  read(versionId: string): Promise<PageVersionContent>;
  compare(versions: ComparedVersions): Promise<PageComparison>;
  /** Keeps what is on the page now under a name, with every edit that is saved. */
  nameCurrent(name: string): Promise<PageVersion>;
  /** An empty name takes it away. */
  rename(versionId: string, name: string): Promise<PageVersion>;
  /** Nothing brings it back. */
  remove(versionId: string): Promise<void>;
  /**
   * Gives the page the content of a version. The API refuses that with `PAGE_CHANGED` when the page has
   * another revision than the one that the user saw. Without `revision`, it takes the place of any other.
   */
  restore(versionId: string, revision?: number): Promise<PageVersion>;
}

/** Reads and changes the versions of a page. */
export function usePageVersions(workspaceId: string, pageId: string): PageVersionRequests {
  const { $api } = useNuxtApp();
  const pagePath = "/api/v1/workspaces/{workspaceId}/pages/{pageId}";
  const path = { workspaceId, pageId };
  const toVersion = (versionId: string) => ({ path: { ...path, versionId } });

  return {
    loadPage: (page) =>
      unwrap($api.GET(`${pagePath}/versions`, { params: { path, query: { page } } })),
    read: (versionId) =>
      unwrap($api.GET(`${pagePath}/versions/{versionId}`, { params: toVersion(versionId) })),
    compare: (query) => unwrap($api.GET(`${pagePath}/comparison`, { params: { path, query } })),
    nameCurrent: (name) =>
      unwrap($api.POST(`${pagePath}/versions`, { params: { path }, body: { name } })),
    rename: (versionId, name) =>
      unwrap(
        $api.PATCH(`${pagePath}/versions/{versionId}`, {
          params: toVersion(versionId),
          body: { name },
        }),
      ),
    async remove(versionId) {
      await unwrap(
        $api.DELETE(`${pagePath}/versions/{versionId}`, { params: toVersion(versionId) }),
      );
    },
    restore: (versionId, revision) =>
      unwrap(
        $api.POST(`${pagePath}/versions/{versionId}/restore`, {
          params: toVersion(versionId),
          body: { revision },
        }),
      ),
  };
}
