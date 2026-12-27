import type { components } from "~/generated/api";

type Workspace = components["schemas"]["v1WorkspaceView"];

/**
 * The workspace that the page is about, for the frame around the page. `undefined` on every other
 * page and while the user cannot see the workspace. Pages use `useWorkspaceAddress()` instead.
 */
export function useOpenWorkspace(): Readonly<Ref<Workspace | undefined>> {
  return readonly(openWorkspaceState());
}

/** Names `workspace` in the frame for as long as the calling page is open. */
export function announceOpenWorkspace(workspace: Ref<Workspace | undefined>): void {
  const openWorkspace = openWorkspaceState();
  watch(
    workspace,
    (current) => {
      openWorkspace.value = current;
    },
    { immediate: true },
  );
  onScopeDispose(() => {
    openWorkspace.value = undefined;
  });
}

function openWorkspaceState(): Ref<Workspace | undefined> {
  return useState<Workspace | undefined>("open-workspace", () => undefined);
}
