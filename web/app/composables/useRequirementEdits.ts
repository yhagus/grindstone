/** The requirements of a transition that the user is editing. */
interface RequirementEdit {
  /** What was stored when the edit started, or when it last moved on top of a newer state. */
  original: readonly EditedRequirement[];
  edited: readonly EditedRequirement[];
  /** Whether somebody else changed the same requirements since. */
  isContested: boolean;
}

export interface RequirementEdits {
  /** The IDs of the transitions with unsaved requirements. */
  editedIds: ComputedRef<ReadonlySet<string>>;
  /** The requirements of a transition with the edit of the user, if there is one. */
  read(transition: WorkflowTransition): readonly EditedRequirement[];
  isContested(transitionId: string): boolean;
  edit(transition: WorkflowTransition, edited: readonly EditedRequirement[]): void;
  discard(transitionId: string): void;
}

/**
 * Holds the unsaved requirements of every transition of the open workflow, so that the user can look at
 * another transition in between. Whenever the stored ones change, each edit moves on top of them. An edit
 * ends once it is stored, or when its transition is deleted.
 */
export function useRequirementEdits(
  readTransitions: () => readonly WorkflowTransition[],
): RequirementEdits {
  const edits = shallowRef<ReadonlyMap<string, RequirementEdit>>(new Map());

  /**
   * The drafts of what is stored. They stay the same as long as it does, because the forms tell the steps of an
   * approval apart by the IDs of their drafts.
   */
  const storedDrafts = new WeakMap<readonly StoredRequirement[], readonly EditedRequirement[]>();
  function readStored(requirements: readonly StoredRequirement[]): readonly EditedRequirement[] {
    const drafts = storedDrafts.get(requirements) ?? toEditedRequirements(requirements);
    storedDrafts.set(requirements, drafts);
    return drafts;
  }

  function replace(transitionId: string, edit: RequirementEdit | undefined): void {
    const replaced = new Map(edits.value);
    if (edit && !areSameRequirements(edit.original, edit.edited)) replaced.set(transitionId, edit);
    else replaced.delete(transitionId);
    edits.value = replaced;
  }

  function moveOnTop(
    { original, edited, isContested }: RequirementEdit,
    transition: WorkflowTransition,
  ): RequirementEdit {
    const stored = readStored(transition.requirements);
    return {
      original: stored,
      edited: rebaseRequirements(original, edited, stored),
      isContested: isContested || !areSameRequirements(original, stored),
    };
  }

  watch(readTransitions, (transitions) => {
    for (const [transitionId, edit] of edits.value) {
      const transition = transitions.find(({ id }) => id === transitionId);
      replace(transitionId, transition && moveOnTop(edit, transition));
    }
  });

  return {
    editedIds: computed(() => new Set(edits.value.keys())),
    read: ({ id, requirements }) => edits.value.get(id)?.edited ?? readStored(requirements),
    isContested: (transitionId) => edits.value.get(transitionId)?.isContested ?? false,
    edit({ id, requirements }, edited) {
      const { original = readStored(requirements), isContested = false } =
        edits.value.get(id) ?? {};
      replace(id, { original, edited, isContested });
    },
    discard: (transitionId) => replace(transitionId, undefined),
  };
}
