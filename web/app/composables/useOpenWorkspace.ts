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
 * Names `workspace` in the frame for as long as the calling page is open. `isMissing` says that the page
 * has given up on finding one.
 */
export function announceOpenWorkspace(
  workspace: Ref<Workspace | undefined>,
  isMissing: Ref<boolean>,
): void {
  const openWorkspace = openWorkspaceState();
  const hasNoWorkspace = missingWorkspaceState();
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
  });
}

function openWorkspaceState(): Ref<Workspace | undefined> {
  return useState<Workspace | undefined>("open-workspace", () => undefined);
}

function missingWorkspaceState(): Ref<boolean> {
  return useState("open-workspace-missing", () => false);
}
