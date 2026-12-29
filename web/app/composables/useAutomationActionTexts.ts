import { automationMessages } from "~/messages/automations";

interface AutomationActionTexts {
  /**
   * What an action of a rule does, with the names of the people but without the text of a comment. Until the
   * people are loaded, it says only the kind.
   */
  describeAction(action: AutomationAction): string;
  /** Why the people have no names, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  reload(): Promise<void>;
}

/** Puts the actions of automation rules into words, in the current language. */
export function useAutomationActionTexts(workspaceId: string): AutomationActionTexts {
  const messages = useMessages(automationMessages);
  const { people, failure, reload, nameOptions } = useAssignablePeople(
    workspaceId,
    () => undefined,
  );

  function namePeople(userIds: readonly string[] = []): string {
    const names = nameOptions(userIds);
    return userIds.map((id) => names[id]).join(", ");
  }

  return {
    failure,
    reload,
    describeAction({ kind, userIds, days = 0 }) {
      const { assign, notify, comment, dueDate, unknownAction } = messages.value.summary;
      const { kinds } = messages.value.fields.actions;
      switch (kind) {
        case "assign":
          return people.value ? assign(namePeople(userIds)) : kinds[kind];
        case "notify":
          return people.value ? notify(namePeople(userIds)) : kinds[kind];
        case "comment":
          return comment;
        case "set_due_date":
          return dueDate(days);
        default:
          // The API can be newer than this build.
          return unknownAction;
      }
    },
  };
}
