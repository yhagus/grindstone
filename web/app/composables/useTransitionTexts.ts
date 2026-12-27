import { transitionMessages } from "~/messages/transitions";
import { workspacePermissionMessages } from "~/messages/workspacePermissions";

interface TransitionTexts {
  /** Which work items a role covers with a transition. Says "Not allowed" without any condition. */
  describeConditions(conditions: readonly GrantCondition[]): string;
}

/** Says in the current language when a role may use a transition. */
export function useTransitionTexts(): TransitionTexts {
  const messages = useMessages(transitionMessages);
  const permissionMessages = useMessages(workspacePermissionMessages);

  return {
    describeConditions(conditions) {
      if (conditions.length === 0) return messages.value.notAllowed;
      return conditions
        .map((condition) => permissionMessages.value.conditions[condition])
        .join(` ${messages.value.or} `);
    },
  };
}
