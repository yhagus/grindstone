import { customFieldMessages } from "~/messages/customFields";

/**
 * Returns a function that writes a value of a custom field for reading, in the language and the formats
 * of the user. It returns `undefined` for no value. People have their names from the members of the
 * workspace.
 */
export function useFieldValueTexts(
  workspaceId: string,
): (field: CustomField, value: CustomFieldValue) => string | undefined {
  const messages = useMessages(customFieldMessages);
  const { data: members } = useWorkspaceMembers(workspaceId);

  function namePerson(userId: string): string {
    const member = members.value?.find(({ user }) => user.id === userId);
    return member?.user.name ?? messages.value.value.unknownPerson;
  }
  return useAnswerTexts(namePerson);
}

/** The same for values outside a workspace, whose fields are never about people unless `namePerson` knows them. */
export function useAnswerTexts(
  namePerson: (userId: string) => string = (userId) => userId,
): (field: CustomField, value: CustomFieldValue) => string | undefined {
  const messages = useMessages(customFieldMessages);
  const { formatCalendarDate, formatDateTime } = useDates();

  function describeText(field: CustomField, text: string): string {
    switch (field.type) {
      case "select":
        return nameOption(field, text);
      case "user":
        return namePerson(text);
      case "currency":
        return `${text} ${field.config.currency ?? ""}`.trim();
      case "percentage":
        return `${text}%`;
      case "date":
        return formatCalendarDate(text);
      case "date_time":
        return formatDateTime(text);
      default:
        return text;
    }
  }

  return (field, value) => {
    if (value === null) return undefined;
    if (typeof value === "boolean") {
      return value ? messages.value.value.yes : messages.value.value.no;
    }
    if (typeof value === "string") return describeText(field, value);
    const describeId = (id: string): string =>
      field.type === "users" ? namePerson(id) : nameOption(field, id);
    return value.map(describeId).join(", ");
  };
}

function nameOption({ config }: CustomField, optionId: string): string {
  return config.options.find(({ id }) => id === optionId)?.name ?? optionId;
}
