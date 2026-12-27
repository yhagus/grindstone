import { customFieldMessages } from "~/messages/customFields";

interface CustomFieldTexts {
  /** What the definition of a number allows, such as "IDR, up to 2 decimals". Absent for other types. */
  describeLimits(field: CustomField): string | undefined;
  /** What to enter instead, for a value that the API refused. */
  describeInvalidValue(field: CustomField): string;
}

/** Puts the definition of a custom field into words, in the current language. */
export function useCustomFieldTexts(): CustomFieldTexts {
  const messages = useMessages(customFieldMessages);

  return {
    describeLimits({ type, config }) {
      if (!isNumeric(type)) return undefined;
      const { decimals, from, to } = messages.value.value;
      const { currency, min, max } = config;
      return [
        type === "percentage" ? "%" : currency,
        decimals(config.decimals ?? MOST_DECIMALS),
        min && from(min),
        max && to(max),
      ]
        .filter(Boolean)
        .join(", ");
    },
    describeInvalidValue: ({ type }) => messages.value.value.invalid[type],
  };
}
