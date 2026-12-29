import { customFieldMessages } from "~/messages/customFields";
import { transitionRequirementMessages } from "~/messages/transitionRequirements";
import { workItemEditMessages } from "~/messages/workItemEdits";

/** Returns a function that says why a work item stopped the edit of several, each reason once. */
export function useWorkItemEditRefusals(workspaceId: string): (refusal: EditRefusal) => string[] {
  const messages = useMessages(workItemEditMessages);
  const requirementTexts = useMessages(transitionRequirementMessages);
  const fieldTexts = useMessages(customFieldMessages);
  const { describeInvalidValue } = useCustomFieldTexts();
  const { describeRequirement } = useRequirementTexts(workspaceId);
  const { fields } = useWorkItemQueryFields(workspaceId);
  const { describeApiError } = useApiErrorMessages();

  /** `path` begins with the name of the field in the request. */
  function explainValue(path: readonly string[]): string {
    const { invalid } = messages.value;
    const [name = "", key = ""] = path;
    if (name === "customFields") {
      const custom = fields.value?.find((field) => field.key === key)?.custom;
      return custom
        ? `${custom.name}: ${describeInvalidValue(custom)}`
        : fieldTexts.value.value.notUsed;
    }
    const field = listFields(invalid).find((known) => known === name.split("[")[0]);
    return field ? invalid[field] : messages.value.reasons.invalid;
  }

  function explainRequirement(requirement: Omit<JudgedRequirement, "isMet">): string {
    const text = messages.value.reasons.unmet(describeRequirement(requirement));
    const { approvalState } = requirement;
    if (!approvalState) return text;
    return `${text}. ${requirementTexts.value.outcome.approvalStates[approvalState]}`;
  }

  function explain({
    field,
    errorCode,
    requirement,
    unfinishedSubItems,
  }: EditRefusal["details"][number]): string {
    const { reasons } = messages.value;
    switch (errorCode) {
      case "AUTH_FORBIDDEN":
        return reasons.forbidden;
      case "NOT_FOUND":
        return reasons.gone;
      case "WORK_ITEM_CHANGED":
      case "STATUS_CHANGED":
        return reasons.changed;
      case "PROJECT_ARCHIVED":
        return reasons.projectArchived;
      case "WORK_ITEM_ARCHIVED":
        return reasons.archived;
      case "TRANSITION_REQUIREMENTS_UNMET":
        return requirement ? explainRequirement(requirement) : reasons.invalid;
      case "TRANSITION_CONFIRMATION_REQUIRED": {
        const { total = 0, hiddenCount = 0 } = unfinishedSubItems ?? {};
        return reasons.unfinished(total + hiddenCount);
      }
      case "VALIDATION_FAILED":
        // It starts with the position of the work item, as in items.2.typeId.
        return explainValue(field.split(".").slice(2));
      default:
        return describeApiError(undefined);
    }
  }

  return ({ details }) => [...new Set(details.map(explain))];
}
