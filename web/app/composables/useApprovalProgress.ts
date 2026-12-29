/** The newest requests, among which is any that still counts for the present status in practice. */
const REQUESTS_TO_JUDGE = 20;

/**
 * Follows the approval that a refused move lacks, after each message about the approvals of the work item. It is
 * `undefined` until such a message comes, because the refusal itself says what counted then. `readLacking` gives
 * the transition as long as the refusal is shown, and another object for another refusal.
 */
export function useApprovalProgress(
  workspaceId: string,
  readItem: () => WorkItem,
  readLacking: () => TransitionEnds | undefined,
): Readonly<ShallowRef<ApprovalState | undefined>> {
  const { loadRequests } = useApprovalCalls(workspaceId, readItem().id);
  const progress = shallowRef<ApprovalState>();

  watch(readLacking, () => {
    progress.value = undefined;
  });
  useLiveApprovals(workspaceId, readItem, async (noteRequests) => {
    const lacking = readLacking();
    if (!lacking) return true;
    noteRequests(1);
    try {
      const { items } = await loadRequests({ limit: REQUESTS_TO_JUDGE });
      if (lacking === readLacking()) progress.value = readApprovalState(items, lacking);
      return true;
    } catch {
      // The refusal still says what counted when the user tried.
      return false;
    }
  });

  return progress;
}
