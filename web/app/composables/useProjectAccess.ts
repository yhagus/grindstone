import type { Middleware } from "openapi-fetch";

/**
 * Asks again for the open project whenever the user may have lost it or a permission in it: when they go
 * to another page of the project or come back to the tab, and when the API answers NOT_FOUND to a
 * request about the project. It also asks when the tree has another revision of the project, because the
 * sidebar can rename it. The page of the project calls this once, for every page below it.
 */
export function useProjectAccess(
  project: Ref<Project | undefined>,
  reload: () => Promise<void>,
): void {
  const { $api } = useNuxtApp();
  const route = useRoute();

  function check(): void {
    if (project.value) void reload();
  }

  watch([() => route.params.identifier, () => route.path], ([address], [previousAddress]) => {
    // Another address loads its project anyway.
    if (address === previousAddress) check();
  });

  const { tree } = useWorkspaceTree();
  watch(
    () => {
      const entry = project.value && tree.value?.find(project.value.id);
      return entry?.isPathOnly === false ? entry.updatedAt : undefined;
    },
    (revision) => {
      if (revision && revision !== project.value?.updatedAt) check();
    },
  );

  onScopeDispose(onTabReturn(check));

  const refusalCheck: Middleware = {
    async onResponse({ response, params }) {
      const { projectId, scopeId } = params.path ?? {};
      const projectIds = [projectId, scopeId];
      if (!project.value || !projectIds.includes(project.value.id)) return;
      if (isRefusal(await readRefusal(response), "NOT_FOUND")) check();
    },
  };
  $api.use(refusalCheck);
  onScopeDispose(() => $api.eject(refusalCheck));
}
