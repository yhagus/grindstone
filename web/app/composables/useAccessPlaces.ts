import type { components } from "~/generated/api";
import { workspaceAccessMessages } from "~/messages/workspaceAccess";

/** Where a member can have access, for a choice. */
export interface AccessPlace extends AccessResource {
  /** What it is and its name, with the way to it. */
  label: string;
  /** Whether the user assigns roles there. That also lets them see the access of others. */
  canAssign: boolean;
}

interface AccessPlaces {
  /** The whole workspace, followed by every project and folder that the user can open. */
  places: ComputedRef<[AccessPlace, ...AccessPlace[]]>;
  /**
   * `membership.assign_roles` when the user has it in at least one of the places, for `useAssignerList()`
   * and what is built on it.
   */
  assignerPermissions: ComputedRef<readonly WorkspacePermission[]>;
}

/** Where members of the open workspace can have access, as far as the tree shows it to the user. */
export function useAccessPlaces(
  workspace: MaybeRefOrGetter<components["schemas"]["v1WorkspaceView"]>,
): AccessPlaces {
  const messages = useMessages(workspaceAccessMessages);
  const { can } = useWorkspacePermissions(workspace);
  const { tree } = useWorkspaceTree();
  const { namePlace } = useTreeNames();

  function toPlace({ kind, id, name }: AccessResource, canAssign: boolean): AccessPlace {
    return { kind, id, name, canAssign, label: `${messages.value.resourceKinds[kind]}: ${name}` };
  }

  function listInTree(known: WorkspaceTree): AccessPlace[] {
    return listEntries(known).flatMap((entry) => {
      const { kind, id } = entry;
      if (entry.isPathOnly || kind === "list" || kind === "page") return [];
      return [toPlace({ kind, id, name: namePlace(known, entry) }, canAssignIn(entry))];
    });
  }

  const places = computed<[AccessPlace, ...AccessPlace[]]>(() => {
    const { id, name } = toValue(workspace);
    const whole = toPlace({ kind: "workspace", id, name }, can("membership.assign_roles"));
    return [whole, ...(tree.value ? listInTree(tree.value) : [])];
  });

  return {
    places,
    // Lists load again with every new value of this, so a change of the workspace itself must not lead to one.
    assignerPermissions: computed(() => {
      const isAssigner =
        can("membership.assign_roles") ||
        (tree.value && listInTree(tree.value).some(({ canAssign }) => canAssign));
      return isAssigner ? ["membership.assign_roles"] : [];
    }),
  };
}
