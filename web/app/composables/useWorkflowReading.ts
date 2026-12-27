import type { components } from "~/generated/api";

interface WorkflowReading {
  /** Whether the user may see the workflows of the workspace. `false` until that is known. */
  canRead: ComputedRef<boolean>;
  /** Whether `canRead` is final. */
  isDecided: ComputedRef<boolean>;
}

/**
 * Whether to offer the workflows of the open workspace to the user. The API checks every request itself.
 * Who may not see them still sees the one of each list that they reach, with `<ListWorkflowSummary>`.
 */
export function useWorkflowReading(
  workspace: MaybeRefOrGetter<components["schemas"]["v1WorkspaceView"] | undefined>,
): WorkflowReading {
  const { can, isLoaded } = useWorkspacePermissions(workspace);
  const { tree, isLoading: isTreeLoading } = useWorkspaceTree();

  const canRead = computed(
    () =>
      WORKFLOW_READING_PERMISSIONS.some(can) ||
      (tree.value !== undefined &&
        holdsSomewhere(tree.value, WORKFLOW_READING_PERMISSIONS_ANYWHERE)),
  );
  return {
    canRead,
    // The tree can still show such a permission in a project or list.
    isDecided: computed(
      () => isLoaded.value && (canRead.value || tree.value !== undefined || !isTreeLoading.value),
    ),
  };
}
