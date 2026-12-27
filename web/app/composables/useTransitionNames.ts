/** A transition with the workflow that it belongs to. */
interface KnownTransition {
  name: string;
  workflowName: string;
}

interface TransitionNames {
  /** The transition that a grant names. `undefined` while, or because, the user cannot know it. */
  find(target: string): KnownTransition | undefined;
  /** The workflows to choose a transition from. `undefined` until they are loaded. */
  workflows: Ref<Workflow[] | undefined>;
  /** Why the workflows are not loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  reload(): Promise<void>;
}

/**
 * Names the transitions in the grants of the open workspace. Not everybody who sees such a grant may read
 * the workflows. Nothing is asked for them then, so show a text without names and never the IDs.
 */
export function useTransitionNames(): TransitionNames {
  const workspace = useOpenWorkspace();
  const { canRead } = useWorkflowReading(workspace);
  const { workflows, failure, reload } = useWorkflowList(workspace.value?.id ?? "none", canRead);
  // The user may have added a transition in another tab.
  onScopeDispose(onTabReturn(() => void reload()));

  const known = computed(
    () =>
      new Map(
        workflows.value?.flatMap((workflow) =>
          listTransitions(workflow).map(({ name, transition }): [string, KnownTransition] => [
            toTransitionTarget(transition),
            { name, workflowName: workflow.name },
          ]),
        ),
      ),
  );

  return { find: (target) => known.value.get(target), workflows, failure, reload };
}
