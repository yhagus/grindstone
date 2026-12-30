import { automationMessages } from "~/messages/automations";

interface AutomationTexts {
  /**
   * The event that starts a rule, as a sentence without its end. `statuses` has their names, from
   * `useAutomationStatuses()`. Without the names that it needs, which may not be loaded, it says only the kind.
   */
  describeEvent(event: AutomationEvent, statuses?: Record<string, string>): string;
  /** A permission with the field that it is for, such as "Edit fields: Assignees". */
  describeGrant(grant: WorkspaceGrant): string;
}

/** Puts the parts of automation rules into words, in the current language. */
export function useAutomationTexts(workspaceId: string): AutomationTexts {
  const messages = useMessages(automationMessages);
  const { nameOf } = usePermissionTexts();
  const { fields } = useWorkItemQueryFields(workspaceId);

  /** The name of a standard or custom field, or its key when nobody knows it any more. */
  const nameField = (key: string): string =>
    fields.value?.find((field) => field.key === key)?.name ?? key;

  return {
    describeEvent({ kind, fromStatusId, toStatusId, field = "" }, statuses) {
      const { kinds, unknownStatus } = messages.value.fields.trigger;
      const nameStatus = (id = ""): string => statuses?.[id] ?? unknownStatus;
      const { created, entered, enteredFrom, changed, unknownEvent } = messages.value.summary;
      switch (kind) {
        case "webhook.received":
          return kinds[kind];
        case "work_item.created":
          return created;
        case "status.entered":
          if (!statuses) return kinds[kind];
          return fromStatusId
            ? enteredFrom(nameStatus(toStatusId), nameStatus(fromStatusId))
            : entered(nameStatus(toStatusId));
        case "field.changed":
          return fields.value ? changed(nameField(field)) : kinds[kind];
        default:
          // The API can be newer than this build.
          return unknownEvent;
      }
    },
    describeGrant: ({ permission, target }) =>
      target === "" ? nameOf(permission) : `${nameOf(permission)}: ${nameField(target)}`,
  };
}
