import { treeMessages } from "~/messages/tree";

interface TreeErrors {
  name: ComputedRef<string | undefined>;
  /** About the place that the user chose for a folder, list or page. */
  destination: ComputedRef<string | undefined>;
  /** What concerns no single field. */
  problem: ComputedRef<string | undefined>;
}

/**
 * Explains why the API refused to change the tree. `describeConflict` says what to do when somebody else
 * changed it in the meantime, and `isMove` whether the change was to another place.
 */
export function useTreeErrors(
  error: Ref<unknown>,
  describeConflict: () => string,
  isMove: () => boolean = () => false,
): TreeErrors {
  const messages = useMessages(treeMessages);
  const { describeApiError } = useApiErrorMessages();

  // The name of a page is its title.
  const name = computed(() =>
    rejectedFields(error.value).some((field) => field === "name" || field === "title")
      ? messages.value.errors.nameInvalid
      : undefined,
  );
  const destination = computed(() => {
    const { errors } = messages.value;
    if (rejectedFields(error.value).includes("parentId")) return errors.destinationGone;
    if (isRefusal(error.value, "MOVE_INTO_DESCENDANT")) return errors.intoDescendant;
    if (isRefusal(error.value, "MOVE_OUTSIDE_PROJECT")) return errors.outsideProject;
    if (isRefusal(error.value, "DELEGATION_EXCEEDED")) return errors.exceeds;
    if (isRefusal(error.value, "PAGE_OWNER_EXCLUDED")) return describeApiError(error.value);
    return undefined;
  });
  const problem = computed(() => {
    if (!error.value || name.value || destination.value) return undefined;
    if (isTreeConflict(error.value)) return describeConflict();
    if (isRefusal(error.value, "AUTH_FORBIDDEN")) {
      return messages.value.errors[isMove() ? "moveForbidden" : "forbidden"];
    }
    if (isRefusal(error.value, "NOT_FOUND")) return messages.value.errors.gone;
    return describeApiError(error.value);
  });

  return { name, destination, problem };
}

/** Whether somebody else changed a project, folder, list or page since the refused edit started. */
export function isTreeConflict(error: unknown): boolean {
  return (["TREE_CHANGED", "PROJECT_CHANGED", "PAGE_CHANGED"] as const).some((code) =>
    isRefusal(error, code),
  );
}
