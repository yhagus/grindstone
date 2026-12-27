import { workspacePermissionMessages } from "~/messages/workspacePermissions";

interface PermissionTexts {
  nameOf(permission: string): string;
  /** `group` as in the catalog. */
  groupOf(group: string): string;
  /** What limits the grant, such as "Created by me". Empty for a permission that has no limits. */
  limitsOf(grant: WorkspaceGrant, permission: CatalogPermission): string;
}

/** Names what roles can give, in the current language. */
export function usePermissionTexts(): PermissionTexts {
  const messages = useMessages(workspacePermissionMessages);

  function describeTarget(target: string): string {
    if (target === "") return messages.value.everyField;
    const [from = "", to] = target.split(":");
    return to === undefined
      ? messages.value.oneField(from)
      : messages.value.oneTransition(from, to);
  }

  return {
    nameOf: (permission) => describe(messages.value.names, permission),
    groupOf: (group) => describe(messages.value.groups, group),
    limitsOf({ condition, target }, permission) {
      const limits: string[] = [];
      if (permission.target !== "NONE") limits.push(describeTarget(target));
      if (permission.conditions.length > 1) limits.push(messages.value.conditions[condition]);
      return limits.join(", ");
    },
  };
}

/** The API can be newer than this build. What it added then keeps its own name. */
function describe(texts: Record<string, string | undefined>, key: string): string {
  return texts[key] ?? key;
}
