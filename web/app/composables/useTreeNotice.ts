/** Something that did not work out in the tree, where no form is open to say so. */
export type TreeProblem =
  | { kind: "not-renamed"; name: string; error: unknown }
  /** `error` is absent when the place was gone before its turn. `dropped` names the moves after it. */
  | { kind: "not-moved"; name: string; error?: unknown; dropped: string[] }
  /** The user lost access to the project `name`. */
  | { kind: "project-lost"; name: string }
  /** The API saved a change, but the tree could not be loaded after it. */
  | { kind: "not-refreshed" }
  /** There are as many favorites as the account can hold. */
  | { kind: "favorites-full" };

interface TreeNoticeControl {
  /** Read out for users of a screen reader. */
  announcement: Readonly<Ref<string>>;
  problem: Readonly<Ref<TreeProblem | undefined>>;
  /** Also takes away the problem before it, unless the tree on the screen is still out of date. */
  announce(text: string): void;
  reportProblem(problem: TreeProblem): void;
  clearNotice(): void;
}

/** What `<TreeNotice>` says about the last change of the tree, wherever it was started. */
export function useTreeNotice(): TreeNoticeControl {
  const announcement = useState("tree-announcement", () => "");
  const problem = useState<TreeProblem | undefined>("tree-problem", () => undefined);

  return {
    announcement: shallowReadonly(announcement),
    problem: shallowReadonly(problem),
    announce(text) {
      if (problem.value?.kind !== "not-refreshed") problem.value = undefined;
      announcement.value = "";
      // The same text again is read out only when it was gone in between.
      void nextTick(() => {
        announcement.value = text;
      });
    },
    reportProblem(found) {
      announcement.value = "";
      problem.value = found;
    },
    clearNotice() {
      announcement.value = "";
      problem.value = undefined;
    },
  };
}
