import { fieldSettingsMessages } from "~/messages/fieldSettings";

interface FieldSettingTexts {
  /** What a new work item gets, such as "required, default: Staging". */
  describeSettings(formField: FormField): string;
  /** What a project or list itself decides about a field. */
  describeActivation(field: CustomField, activation: FieldActivation): string;
}

/** Puts the settings of custom fields into words, in the current language. */
export function useFieldSettingTexts(workspaceId: string): FieldSettingTexts {
  const messages = useMessages(fieldSettingsMessages);
  const describeValue = useFieldValueTexts(workspaceId);

  function describeSettings({ field, isRequired, defaultValue }: FormField): string {
    const { settings } = messages.value;
    const value = describeValue(field, defaultValue);
    return [
      isRequired ? settings.required : settings.optional,
      value === undefined ? settings.noDefault : settings.default(value),
    ].join(", ");
  }

  return {
    describeSettings,
    describeActivation(field, { decision, ...settings }) {
      return decision === "on"
        ? describeSettings({ field, ...settings })
        : messages.value.settings[decision];
    },
  };
}
