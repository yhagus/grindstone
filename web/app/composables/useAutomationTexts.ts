import { automationMessages } from "~/messages/automations";

interface AutomationTexts {
  /**
   * The event that starts a rule, as a sentence without its end. `statuses` has their names, from
   * `useAutomationStatuses()`.
   */
  describeEvent(event: AutomationEvent, statuses: Record<string, string> | undefined): string;
  /** The name of a standard or custom field, or its key when nobody knows it any more. */
  nameField(key: string): string;
  /** A permission with the field that it is for, such as "Edit fields: Assignees". */
  describeGrant(grant: WorkspaceGrant): string;
}

/** Puts the parts of automation rules into words, in the current language. */
export function useAutomationTexts(workspaceId: string): AutomationTexts {
  const messages = useMessages(automationMessages);
  const { nameOf } = usePermissionTexts();
  const { fields } = useWorkItemQueryFields(workspaceId);

  const nameField = (key: string): string =>
    fields.value?.find((field) => field.key === key)?.name ?? key;

  return {
    nameField,
    describeEvent({ kind, fromStatusId, toStatusId, field = "" }, statuses) {
      const nameStatus = (id = ""): string =>
        statuses?.[id] ?? messages.value.fields.trigger.unknownStatus;
      const { created, entered, enteredFrom, changed, unknownEvent } = messages.value.summary;
      switch (kind) {
        case "work_item.created":
          return created;
        case "status.entered":
          return fromStatusId
            ? enteredFrom(nameStatus(toStatusId), nameStatus(fromStatusId))
            : entered(nameStatus(toStatusId));
        case "field.changed":
          return changed(nameField(field));
        default:
          // The API can be newer than this build.
          return unknownEvent;
      }
    },
    describeGrant: ({ permission, target }) =>
      target === "" ? nameOf(permission) : `${nameOf(permission)}: ${nameField(target)}`,
  };
}
