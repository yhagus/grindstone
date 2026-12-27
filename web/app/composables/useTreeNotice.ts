/** Something that did not work out in the tree, where no form is open to say so. */
export type TreeProblem =
  | { kind: "not-renamed"; name: string; error: unknown }
  /** `error` is absent when the place was gone before its turn. `dropped` names the moves after it. */
  | { kind: "not-moved"; name: string; error?: unknown; dropped: string[] }
  /** The user left the workspace before it was the turn of these moves. */
  | { kind: "not-sent"; names: string[] }
  /** The user lost access to the project `name`. */
  | { kind: "project-lost"; name: string }
  /** The API saved a change, but the tree could not be loaded after it. */
  | { kind: "not-refreshed" }
  /** There are as many favorites as the account can hold. */
  | { kind: "favorites-full" }
  /** The API refused what the user added to the favorites. */
  | { kind: "pins-refused" };

interface TreeNoticeControl {
  /** Read out for users of a screen reader. */
  announcement: Readonly<Ref<string>>;
  problem: Readonly<Ref<TreeProblem | undefined>>;
  /** Also takes away the problem before it, unless the tree on the screen is still out of date. */
  announce(text: string): void;
  /**
   * The notice is about the open workspace, or else about `workspaceId`, for something that ends after the
   * user has left. They read it when they come back.
   */
  reportProblem(problem: TreeProblem, workspaceId?: string): void;
  clearNotice(): void;
}

/**
 * What `<TreeNotice>` says about the last change of the tree in the open workspace, wherever it was started.
 */
export function useTreeNotice(): TreeNoticeControl {
  const workspace = useOpenWorkspace();
  const { announcement, problems } = useTreeMemory();
  const problem = computed(() => workspace.value && problems.value[workspace.value.id]);

  function dropProblem(): void {
    if (!workspace.value) return;
    const { [workspace.value.id]: _, ...others } = problems.value;
    problems.value = others;
  }

  return {
    announcement: shallowReadonly(announcement),
    problem,
    announce(text) {
      if (problem.value?.kind !== "not-refreshed") dropProblem();
      announcement.value = "";
      // The same text again is read out only when it was gone in between.
      void nextTick(() => {
        announcement.value = text;
      });
    },
    reportProblem(found, workspaceId = workspace.value?.id) {
      if (!workspaceId) return;
      if (workspaceId === workspace.value?.id) announcement.value = "";
      problems.value = { ...problems.value, [workspaceId]: found };
    },
    clearNotice() {
      announcement.value = "";
      dropProblem();
    },
  };
}
