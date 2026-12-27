interface TreeMemory {
  /** The branches that a page or a move opened. */
  revealedIds: Ref<ReadonlySet<string>>;
  /** The moves that the API has not answered yet, the first one sent. */
  pendingMoves: Ref<readonly TreeMove[]>;
  /** Whether somebody sends them already. */
  isSendingMoves: Ref<boolean>;
  /** What is read out about the open workspace. */
  announcement: Ref<string>;
  /** What did not work out, by the ID of the workspace that it is about. */
  problems: Ref<Readonly<Record<string, TreeProblem>>>;
  /** Drops what the user has seen of a workspace that they leave. Its moves still come to their end. */
  forgetWorkspace(workspaceId: string): void;
  /** Drops everything, because the next user must not learn of it. */
  forgetEverything(): void;
}

/**
 * What the tree knows beside the answers of the API. Nuxt does not drop this with the data of a page, so
 * `plugins/identity-data.ts` does. Keep nothing else about a tree outside `useAsyncData()`.
 */
export function useTreeMemory(): TreeMemory {
  const revealedIds = useState<ReadonlySet<string>>("tree-revealed-branches", () => new Set());
  const pendingMoves = useState<readonly TreeMove[]>("tree-pending-moves", () => []);
  const isSendingMoves = useState("tree-is-sending-moves", () => false);
  const announcement = useState("tree-announcement", () => "");
  const problems = useState<Readonly<Record<string, TreeProblem>>>("tree-problems", () => ({}));

  return {
    revealedIds,
    pendingMoves,
    isSendingMoves,
    announcement,
    problems,
    forgetWorkspace(workspaceId) {
      revealedIds.value = new Set();
      announcement.value = "";
      const { [workspaceId]: _, ...others } = problems.value;
      problems.value = others;
    },
    forgetEverything() {
      revealedIds.value = new Set();
      pendingMoves.value = [];
      announcement.value = "";
      problems.value = {};
    },
  };
}
