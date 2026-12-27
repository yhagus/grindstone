import type { components } from "~/generated/api";

type Workspace = components["schemas"]["v1WorkspaceView"];

/**
 * The workspace that the page is about, for the frame around the page. `undefined` on every other
 * page and while the user cannot see the workspace. Pages use `useWorkspaceAddress()` instead.
 */
export function useOpenWorkspace(): Readonly<Ref<Workspace | undefined>> {
  return readonly(openWorkspaceState());
}

/** Whether the address leads to a workspace that the API has not named yet. */
export function useIsOpeningWorkspace(): ComputedRef<boolean> {
  const route = useRoute();
  const openWorkspace = openWorkspaceState();
  const hasNoWorkspace = missingWorkspaceState();
  return computed(
    () => Boolean(route.params.workspace) && !openWorkspace.value && !hasNoWorkspace.value,
  );
}

/**
 * Asks the API again for the open workspace and the permissions of the user in it, so that the page and
 * the frame follow a lost membership or permission. Does nothing on a page outside any workspace.
 */
export async function reloadOpenWorkspace(): Promise<void> {
  await workspaceReloadState().value?.();
}

/**
 * Names `workspace` in the frame for as long as the calling page is open. `isMissing` says that the page
 * has given up on finding one. `reload` asks the API again for it and for the permissions in it.
 */
export function announceOpenWorkspace(
  workspace: Ref<Workspace | undefined>,
  isMissing: Ref<boolean>,
  reload: () => Promise<void>,
): void {
  const openWorkspace = openWorkspaceState();
  const hasNoWorkspace = missingWorkspaceState();
  const workspaceReload = workspaceReloadState();
  workspaceReload.value = reload;
  watch(
    [workspace, isMissing],
    ([current, isGone]) => {
      openWorkspace.value = current;
      hasNoWorkspace.value = isGone;
    },
    { immediate: true },
  );
  onScopeDispose(() => {
    openWorkspace.value = undefined;
    hasNoWorkspace.value = false;
    workspaceReload.value = undefined;
  });
}

function openWorkspaceState(): Ref<Workspace | undefined> {
  return useState<Workspace | undefined>("open-workspace", () => undefined);
}

function missingWorkspaceState(): Ref<boolean> {
  return useState("open-workspace-missing", () => false);
}

function workspaceReloadState(): Ref<(() => Promise<void>) | undefined> {
  return useState<(() => Promise<void>) | undefined>("open-workspace-reload", () => undefined);
}
