import { Copy, Globe, Pencil, Trash2, UserMinus, UserPlus } from "@lucide/vue";

import { publicationMessages } from "~/messages/publications";
import { workItemViewMessages } from "~/messages/workItemViews";

/** What `<WorkItemViewDialog>` asks about. All but the first and the last are about the open view. */
export type ViewTask =
  | "create"
  | "rename"
  | "duplicate"
  | "unshare"
  | "publish"
  | "delete"
  | "arrange";

interface ViewActions {
  /** What the user can do with the open view, for its menu. */
  listActions(): TreeAction[];
  /** Why the last action without a dialog failed. */
  problem: Readonly<Ref<string | undefined>>;
  /** Runs an action, and explains its failure after `lead`. */
  runAction(action: () => Promise<void>, lead?: string): Promise<void>;
}

export function useViewActions(view: OpenView, ask: (task: ViewTask) => void): ViewActions {
  const messages = useMessages(workItemViewMessages);
  const publicationTexts = useMessages(publicationMessages);
  const { describeViewError } = useViewErrors();
  const problem = ref<string>();

  async function runAction(action: () => Promise<void>, lead?: string): Promise<void> {
    problem.value = undefined;
    try {
      await action();
    } catch (failure) {
      problem.value = [lead, describeViewError(failure)].filter(Boolean).join(" ");
    }
  }

  watch(
    () => view.open.value?.id,
    () => {
      problem.value = undefined;
    },
  );

  return {
    listActions() {
      const { value: open } = view.open;
      if (!open) return [];
      const { actions } = messages.value;
      const isShared = open.visibility === "shared";
      const candidates: (TreeAction & { isOffered: boolean })[] = [
        {
          id: "rename",
          label: actions.rename,
          icon: Pencil,
          group: "edit",
          isOffered: open.canEdit,
          run: () => ask("rename"),
        },
        {
          id: "duplicate",
          label: actions.duplicate,
          icon: Copy,
          group: "edit",
          isOffered: true,
          run: () => ask("duplicate"),
        },
        {
          id: "share",
          label: actions.share,
          icon: UserPlus,
          group: "access",
          isOffered: view.canShare && open.canEdit && !isShared,
          run: () => runAction(() => view.setVisibility("shared")),
        },
        {
          id: "unshare",
          label: actions.unshare,
          icon: UserMinus,
          group: "access",
          isOffered: open.canEdit && isShared,
          run: () => ask("unshare"),
        },
        {
          // Also for those who may not publish it, because it says who reads the view.
          id: "publish",
          label: publicationTexts.value.action,
          icon: Globe,
          group: "access",
          isOffered: view.canShare,
          run: () => ask("publish"),
        },
        {
          id: "delete",
          label: actions.delete,
          icon: Trash2,
          group: "lifecycle",
          isOffered: open.canEdit,
          run: () => ask("delete"),
        },
      ];
      return candidates.filter(({ isOffered }) => isOffered);
    },
    problem: readonly(problem),
    runAction,
  };
}
