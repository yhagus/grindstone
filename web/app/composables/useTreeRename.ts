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
  /** The state that the edit started from. The tree can load a newer one meanwhile. */
  const revision = ref(readEntry().updatedAt);

  const { isSubmitting, error, submit } = useFormSubmission(async () => {
    try {
      const changes = { updatedAt: revision.value, name: name.value };
      const renamed = await changeEntry(readEntry(), changes);
      onRenamed(renamed.name);
    } catch (failure) {
      if (isTreeConflict(failure)) {
        // The user now sees the current name and can decide to replace that one.
        await nextTick();
        revision.value = readEntry().updatedAt;
      }
      if (isRefusal(failure, "NOT_FOUND")) onGone?.(failure);
      throw failure;
    }
  });
  const { name: nameError, problem } = useTreeErrors(error, () =>
    messages.value.rename.changedMeanwhile(readEntry().name),
  );

  return { name, isSubmitting, nameError, problem, submit };
}
