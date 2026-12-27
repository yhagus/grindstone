import { treeMessages } from "~/messages/tree";

interface TreeErrors {
  name: ComputedRef<string | undefined>;
  /** About the place that the user chose for a folder or list. */
  destination: ComputedRef<string | undefined>;
  /** What concerns no single field. */
  problem: ComputedRef<string | undefined>;
}

/**
 * Explains why the API refused to change the tree. `describeConflict` says what to do when somebody else
 * changed it in the meantime.
 */
export function useTreeErrors(error: Ref<unknown>, describeConflict: () => string): TreeErrors {
  const messages = useMessages(treeMessages);
  const { describeApiError } = useApiErrorMessages();

  const name = computed(() =>
    rejectedFields(error.value).includes("name") ? messages.value.errors.nameInvalid : undefined,
  );
  const destination = computed(() => {
    const { errors } = messages.value;
    if (rejectedFields(error.value).includes("parentId")) return errors.destinationGone;
    if (isRefusal(error.value, "MOVE_INTO_DESCENDANT")) return errors.intoDescendant;
    if (isRefusal(error.value, "MOVE_OUTSIDE_PROJECT")) return errors.outsideProject;
    return undefined;
  });
  const problem = computed(() => {
    if (!error.value || name.value || destination.value) return undefined;
    if (isTreeConflict(error.value)) return describeConflict();
    if (isRefusal(error.value, "AUTH_FORBIDDEN")) return messages.value.errors.forbidden;
    if (isRefusal(error.value, "NOT_FOUND")) return messages.value.errors.gone;
    return describeApiError(error.value);
  });

  return { name, destination, problem };
}

/** Whether somebody else changed a project, folder or list since the refused edit started. */
export function isTreeConflict(error: unknown): boolean {
  return isRefusal(error, "TREE_CHANGED") || isRefusal(error, "PROJECT_CHANGED");
}
