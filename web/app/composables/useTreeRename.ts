import { treeMessages } from "~/messages/tree";

interface TreeRename {
  name: Ref<string>;
  isSubmitting: Ref<boolean>;
  nameError: ComputedRef<string | undefined>;
  /** What is wrong apart from the name itself. */
  problem: ComputedRef<string | undefined>;
  submit(event: Event): Promise<void>;
}

interface TreeRenameEvents {
  onRenamed(name: string): void;
  /** What was edited is gone, and with it perhaps the form. */
  onGone?(error: unknown): void;
}

/**
 * Renames a project, folder or list, for the dialog and for the field in the tree. The text stays after a
 * failure. When somebody else changed it meanwhile, submitting again replaces what they saved.
 */
export function useTreeRename(
  workspaceId: string,
  readEntry: () => ReachedEntry,
  { onRenamed, onGone }: TreeRenameEvents,
): TreeRename {
  const messages = useMessages(treeMessages);
  const { changeEntry } = useTreeRequests(workspaceId);

  const name = ref(readEntry().name);

  const { isSubmitting, error, submit } = useTreeSubmission(readEntry, async (updatedAt) => {
    try {
      const renamed = await changeEntry(readEntry(), { updatedAt, name: name.value });
      onRenamed(renamed.name);
    } catch (failure) {
      if (isRefusal(failure, "NOT_FOUND")) onGone?.(failure);
      throw failure;
    }
  });
  const { name: nameError, problem } = useTreeErrors(error, () =>
    messages.value.rename.changedMeanwhile(readEntry().name),
  );

  return { name, isSubmitting, nameError, problem, submit };
}
